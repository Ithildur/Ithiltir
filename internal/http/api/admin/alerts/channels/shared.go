package channels

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"dash/internal/http/httperr"
	"dash/internal/http/request"
	"dash/internal/model"
	"dash/internal/notify"
	alertstore "dash/internal/store/alert"

	"gorm.io/datatypes"
)

type channelView struct {
	ID                  int64                            `json:"id"`
	Name                string                           `json:"name"`
	Type                model.NotifyType                 `json:"type"`
	Config              any                              `json:"config"`
	Enabled             bool                             `json:"enabled"`
	DeliveryStatus      alertstore.ChannelDeliveryStatus `json:"delivery_status"`
	LastSuccessAt       *string                          `json:"last_success_at"`
	LastFailureAt       *string                          `json:"last_failure_at"`
	ConsecutiveFailures int32                            `json:"consecutive_failures"`
	LastErrorCode       *string                          `json:"last_error_code"`
	LastError           *string                          `json:"last_error"`
	NextRetryAt         *string                          `json:"next_retry_at"`
	NextProbeAt         *string                          `json:"next_probe_at"`
	PendingCount        int64                            `json:"pending_count"`
	BlockedCount        int64                            `json:"blocked_count"`
	CreatedAt           string                           `json:"created_at"`
	UpdatedAt           string                           `json:"updated_at"`
}

func viewFromDelivery(delivery alertstore.ChannelDelivery) channelView {
	channel := delivery.Channel
	config, err := notify.SanitizeConfig(channel.Type, json.RawMessage(channel.Config))
	if err != nil {
		// Keep legacy-invalid channels visible so operators can remove them.
		config = nil
	}
	return channelView{
		ID:                  channel.ID,
		Name:                channel.Name,
		Type:                channel.Type,
		Config:              config,
		Enabled:             channel.Enabled,
		DeliveryStatus:      delivery.Status(),
		LastSuccessAt:       formatOptionalTime(channel.LastSuccessAt),
		LastFailureAt:       formatOptionalTime(channel.LastFailureAt),
		ConsecutiveFailures: channel.ConsecutiveFailures,
		LastErrorCode:       channel.LastErrorCode,
		LastError:           channel.LastError,
		NextRetryAt:         formatOptionalTime(delivery.NextRetryAt),
		NextProbeAt:         formatOptionalTime(delivery.NextProbeAt),
		PendingCount:        delivery.PendingCount,
		BlockedCount:        delivery.BlockedCount,
		CreatedAt:           channel.CreatedAt.Format(time.RFC3339),
		UpdatedAt:           channel.ConfigUpdatedAt.Format(time.RFC3339),
	}
}

func formatOptionalTime(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format(time.RFC3339)
	return &formatted
}

type channelInput struct {
	Name    string          `json:"name"`
	Type    string          `json:"type"`
	Config  json.RawMessage `json:"config"`
	Enabled *bool           `json:"enabled"`
}

func readChannelInput(w http.ResponseWriter, r *http.Request) (model.NotifyChannel, bool) {
	var in channelInput
	if ok := request.DecodeJSONOrWriteError(w, r, &in); !ok {
		return model.NotifyChannel{}, false
	}

	name, err := normalizeChannelName(in.Name)
	if err != nil {
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", err.Error())
		return model.NotifyChannel{}, false
	}
	if in.Enabled == nil {
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", "enabled is required")
		return model.NotifyChannel{}, false
	}

	typ, err := notify.NormalizeType(in.Type)
	if err != nil {
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", err.Error())
		return model.NotifyChannel{}, false
	}
	return model.NotifyChannel{
		Name:    name,
		Type:    typ,
		Config:  datatypes.JSON(in.Config),
		Enabled: *in.Enabled,
	}, true
}

func normalizeChannelName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", errors.New("name is required")
	}
	if utf8.RuneCountInString(name) > 64 {
		return "", errors.New("name must contain at most 64 characters")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", errors.New("name must not contain control characters")
		}
	}
	return name, nil
}
