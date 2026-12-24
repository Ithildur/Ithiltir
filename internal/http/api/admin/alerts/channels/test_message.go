package channels

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"dash/internal/config"
	"dash/internal/model"
	"dash/internal/notify"
	alertstore "dash/internal/store/alert"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

type testMessageInput struct {
	ID      int64  `path:"id" min:"1"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

const testMessageSendTimeout = 10 * time.Second

func testMessageRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/{id}/test",
		"Test alert channel",
		h.testMessageHandler,
	)
}

func (h *handler) testMessageHandler(ctx context.Context, in testMessageInput) (struct{}, error) {
	item, err := loadChannel(ctx, h.store, in.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "channel not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch channel")
	}
	sendCtx, cancelSend := context.WithTimeout(ctx, testMessageSendTimeout)
	defer cancelSend()
	if err := notify.SendTest(sendCtx, item, h.language, notify.Message{Title: in.Title, Body: in.Message}); err != nil {
		return struct{}{}, h.testSendError(ctx, item, err)
	}

	if err := h.recoverTestedChannel(ctx, item.ID, item.Revision); err != nil {
		h.logger.Warn(ctx, "recover tested notification channel failed", err)
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "test message sent but channel recovery failed")
	}
	return struct{}{}, nil
}

func (h *handler) testSendError(ctx context.Context, item *model.NotifyChannel, err error) error {
	deliveryErr := err
	badConfig := errors.Is(err, notify.ErrTestTelegramConfig)
	loginRequired := errors.Is(err, notify.ErrTestMTProtoLogin)
	if badConfig || loginRequired {
		deliveryErr = notify.ErrInvalidConfig
	}
	if recordErr := h.recordTestFailure(ctx, item, deliveryErr); recordErr != nil {
		h.logger.Warn(ctx, "record tested notification channel failure failed", recordErr)
		return routes.Error(http.StatusServiceUnavailable, "db_error", "test message failed and channel status update failed")
	}
	if loginRequired {
		return routes.Error(http.StatusBadRequest, "not_logged_in", err.Error())
	}
	if badConfig || errors.Is(err, notify.ErrInvalidConfig) {
		return routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
	}
	return routes.Error(http.StatusServiceUnavailable, "notify_error", "failed to send test message")
}

func (h *handler) recoverTestedChannel(ctx context.Context, id, revision int64) error {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err := h.store.RecoverChannelNotifications(dbCtx, id, revision, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("recover tested notification channel: %w", err)
	}
	return nil
}

func (h *handler) recordTestFailure(
	ctx context.Context,
	channel *model.NotifyChannel,
	err error,
) error {
	if channel == nil || err == nil {
		return nil
	}
	delivery := notify.Classify(err)
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	storeErr := h.store.RecordChannelFailure(dbCtx, alertstore.ChannelFailure{
		ID:        channel.ID,
		Revision:  channel.Revision,
		Code:      delivery.Code,
		LastError: notify.ErrorSummary(err),
		FailedAt:  time.Now().UTC(),
	})
	if storeErr != nil {
		return fmt.Errorf("record tested notification channel failure: %w", storeErr)
	}
	return nil
}
