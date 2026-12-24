package events

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dash/internal/infra"
	alertstore "dash/internal/store/alert"
	"github.com/Ithildur/EiluneKit/http/routes"
)

const (
	defaultEventLimit = 200
	maxEventLimit     = 500
)

type listView struct {
	Items      []eventView `json:"items"`
	NextCursor *string     `json:"next_cursor"`
	HasMore    bool        `json:"has_more"`
}

type eventView struct {
	ID                 int64    `json:"id"`
	RuleID             int64    `json:"rule_id"`
	RuleGeneration     int64    `json:"rule_generation"`
	ServerID           int64    `json:"server_id"`
	ServerName         string   `json:"server_name"`
	ServerHostname     string   `json:"server_hostname"`
	ServerIP           *string  `json:"server_ip,omitzero"`
	Status             string   `json:"status"`
	Metric             string   `json:"metric"`
	RuleName           string   `json:"rule_name"`
	FirstTriggerAt     string   `json:"first_trigger_at"`
	LastTriggerAt      string   `json:"last_trigger_at"`
	ClosedAt           *string  `json:"closed_at,omitzero"`
	CurrentValue       *float64 `json:"current_value,omitzero"`
	EffectiveThreshold *float64 `json:"effective_threshold,omitzero"`
	CloseReason        *string  `json:"close_reason,omitzero"`
	Title              *string  `json:"title,omitzero"`
	Message            *string  `json:"message,omitzero"`
}

type listRequest struct {
	Status   string `query:"status"`
	ServerID int64  `query:"server_id" min:"1"`
	Limit    int    `query:"limit" min:"1"`
	From     string `query:"from"`
	To       string `query:"to"`
	Cursor   string `query:"cursor"`
	Metric   string `query:"metric"`
}

func listRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/",
		"List alert events",
		h.listHandler,
	)
	r.Get(
		"",
		"List alert events",
		h.listHandler,
	)
}

func (h *handler) listHandler(ctx context.Context, req listRequest) (listView, error) {
	query, err := parseListQuery(req)
	if err != nil {
		return listView{}, routes.Error(http.StatusBadRequest, "invalid_request", "invalid request")
	}

	items, err := infra.WithPGReadTimeout(ctx, func(c context.Context) ([]alertstore.AlertEventItem, error) {
		storeQuery := query
		storeQuery.Limit = query.Limit + 1
		return h.alerts.ListEvents(c, storeQuery)
	})
	if err != nil {
		return listView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch alert events")
	}

	hasMore := len(items) > query.Limit
	if hasMore {
		items = items[:query.Limit]
	}

	var nextCursor *string
	if hasMore && len(items) > 0 {
		cursor := eventCursor(items[len(items)-1])
		nextCursor = &cursor
	}

	return listView{
		Items:      eventViews(items),
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

func parseListQuery(q listRequest) (alertstore.AlertEventQuery, error) {
	status, err := parseStatus(q.Status)
	if err != nil {
		return alertstore.AlertEventQuery{}, err
	}
	from, err := parseTimeParam(q.From)
	if err != nil {
		return alertstore.AlertEventQuery{}, errors.New("invalid from")
	}
	to, err := parseTimeParam(q.To)
	if err != nil {
		return alertstore.AlertEventQuery{}, errors.New("invalid to")
	}
	cursor, err := parseEventCursor(q.Cursor)
	if err != nil {
		return alertstore.AlertEventQuery{}, err
	}
	if from != nil && to != nil && from.After(*to) {
		return alertstore.AlertEventQuery{}, errors.New("from must be before to")
	}

	return alertstore.AlertEventQuery{
		ServerID: q.ServerID,
		Status:   status,
		Metric:   strings.TrimSpace(q.Metric),
		From:     from,
		To:       to,
		Cursor:   cursor,
		Limit:    min(cmp.Or(q.Limit, defaultEventLimit), maxEventLimit),
	}, nil
}

func parseStatus(raw string) (alertstore.EventStatus, error) {
	switch strings.TrimSpace(raw) {
	case "", string(alertstore.EventStatusOpen):
		return alertstore.EventStatusOpen, nil
	case string(alertstore.EventStatusClosed):
		return alertstore.EventStatusClosed, nil
	case string(alertstore.EventStatusAll):
		return alertstore.EventStatusAll, nil
	default:
		return "", errors.New("invalid status")
	}
}

func parseTimeParam(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}
	t = t.UTC()
	return &t, nil
}

func parseEventCursor(raw string) (*alertstore.AlertEventCursor, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	rawAt, rawID, ok := strings.Cut(raw, ",")
	if !ok {
		return nil, errors.New("invalid cursor")
	}
	at, err := time.Parse(time.RFC3339Nano, rawAt)
	if err != nil {
		return nil, errors.New("invalid cursor")
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return nil, errors.New("invalid cursor")
	}
	return &alertstore.AlertEventCursor{LastTriggerAt: at.UTC(), ID: id}, nil
}

func eventCursor(item alertstore.AlertEventItem) string {
	return item.LastTriggerAt.UTC().Format(time.RFC3339Nano) + "," + strconv.FormatInt(item.ID, 10)
}

func eventViews(items []alertstore.AlertEventItem) []eventView {
	if len(items) == 0 {
		return make([]eventView, 0)
	}
	out := make([]eventView, 0, len(items))
	for _, item := range items {
		out = append(out, eventView{
			ID:                 item.ID,
			RuleID:             item.RuleID,
			RuleGeneration:     item.RuleGeneration,
			ServerID:           item.ServerID,
			ServerName:         item.ServerName,
			ServerHostname:     item.ServerHostname,
			ServerIP:           item.ServerIP,
			Status:             string(item.Status),
			Metric:             item.Metric,
			RuleName:           item.RuleName,
			FirstTriggerAt:     item.FirstTriggerAt.UTC().Format(time.RFC3339),
			LastTriggerAt:      item.LastTriggerAt.UTC().Format(time.RFC3339),
			ClosedAt:           formatOptionalTime(item.ClosedAt),
			CurrentValue:       item.CurrentValue,
			EffectiveThreshold: item.EffectiveThreshold,
			CloseReason:        item.CloseReason,
			Title:              item.Title,
			Message:            item.Message,
		})
	}
	return out
}

func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	out := t.UTC().Format(time.RFC3339)
	return &out
}
