package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"dash/internal/lang"
	"dash/internal/model"
)

var (
	ErrTestTelegramConfig = errors.New("invalid config")
	ErrTestMTProtoLogin   = errors.New("mtproto not logged in")
)

func sendConfig(channel *model.NotifyChannel) (any, error) {
	if channel == nil {
		return nil, blockedError("channel_missing", errors.New("channel is nil"))
	}
	cfg, err := DecodeConfig(channel.Type, json.RawMessage(channel.Config))
	if err != nil {
		return nil, fmt.Errorf("notify send channel=%d type=%s action=decode_config: %w: %w", channel.ID, channel.Type, ErrInvalidConfig, err)
	}
	return cfg, nil
}

func Send(ctx context.Context, channel *model.NotifyChannel, msg Message) error {
	cfg, err := sendConfig(channel)
	if err != nil {
		return err
	}
	return send(ctx, channel, cfg, msg)
}

func SendTest(ctx context.Context, channel *model.NotifyChannel, systemLanguage string, custom Message) error {
	messages, cfg, err := testMessages(channel, systemLanguage, custom)
	if err != nil {
		return err
	}
	for _, msg := range messages {
		if err := send(ctx, channel, cfg, msg); err != nil {
			return err
		}
	}
	return nil
}

func testMessages(channel *model.NotifyChannel, systemLanguage string, custom Message) ([]Message, any, error) {
	cfg, err := sendConfig(channel)
	if err != nil {
		if channel != nil && channel.Type == model.NotifyTypeTelegram {
			return nil, nil, ErrTestTelegramConfig
		}
		return nil, nil, err
	}
	language := lang.Resolve(typedLanguage(cfg), systemLanguage)
	switch value := cfg.(type) {
	case TelegramBotConfig:
		return TelegramBotExampleMessages(language), cfg, nil
	case TelegramMTProtoConfig:
		if strings.TrimSpace(value.Session) == "" {
			return nil, nil, ErrTestMTProtoLogin
		}
	}
	msg := DefaultTestMessage(language)
	if title := strings.TrimSpace(custom.Title); title != "" {
		msg.Title = title
	}
	if body := strings.TrimSpace(custom.Body); body != "" {
		msg.Body = body
	}
	return []Message{msg}, cfg, nil
}

func send(ctx context.Context, channel *model.NotifyChannel, cfg any, msg Message) error {
	var action string
	var err error
	switch typed := cfg.(type) {
	case TelegramBotConfig:
		action = "telegram_bot"
		err = sendTelegramBot(ctx, typed, msg)
	case TelegramMTProtoConfig:
		action = "telegram_mtproto"
		err = sendMTProto(ctx, typed, msg)
	case EmailConfig:
		action = "email"
		err = sendSMTP(ctx, typed, msg)
	case WebhookConfig:
		action = "webhook"
		err = sendWebhook(ctx, typed, msg)
	default:
		return blockedError("unsupported_channel_type", fmt.Errorf("unsupported notify type: %s", channel.Type))
	}
	if err != nil {
		return fmt.Errorf("notify send channel=%d type=%s action=%s: %w", channel.ID, channel.Type, action, err)
	}
	return nil
}
