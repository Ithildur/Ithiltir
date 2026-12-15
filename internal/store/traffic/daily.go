package traffic

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrTrafficDailyUnsupported = errors.New("daily traffic requires billing mode")

type TrafficDaily struct {
	ServerID  int64
	Iface     string
	UsageMode UsageMode
	Start     time.Time
	End       time.Time
	Stat      TrafficStat
}

func (s *Store) TrafficDaily(ctx context.Context, q TrafficQuery) ([]TrafficDaily, error) {
	q, err := normalizeTrafficQuery(q)
	if err != nil {
		return nil, err
	}
	if q.ServerID <= 0 {
		return nil, fmt.Errorf("invalid server id")
	}
	if !validTrafficIface(q.Iface) {
		return nil, fmt.Errorf("invalid iface")
	}
	if q.UsageMode != UsageBilling {
		return nil, ErrTrafficDailyUnsupported
	}

	rule, err := newCycleRule(
		q.CycleMode,
		q.BillingStartDay,
		q.BillingAnchorDate,
		q.Location,
	)
	if err != nil {
		return nil, err
	}
	cycle, err := rule.at(q.Ref)
	if err != nil {
		return nil, err
	}
	if q.Period == TrafficPeriodPrev {
		cycle, err = rule.previous(cycle)
		if err != nil {
			return nil, err
		}
	}
	statEnd, cycleComplete := trafficStatEnd(cycle, q.Ref)
	status := trafficSnapshotStatus(cycle, q.Ref)
	effectiveStart, err := s.trafficEffectiveStart(ctx, q.ServerID, q.Iface, cycle.Start, statEnd)
	if err != nil {
		return nil, err
	}
	rows, err := s.fetchTrafficBuckets(ctx, q, cycle, statEnd)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNoTrafficData
	}

	q.Location = cycle.location
	items, err := buildTrafficDaily(q, rows, effectiveStart, statEnd, cycleComplete, status)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrNoTrafficData
	}
	return items, nil
}

func buildTrafficDaily(q TrafficQuery, rows []trafficBucket, effectiveStart, statEnd time.Time, cycleComplete bool, status TrafficSnapshotStatus) ([]TrafficDaily, error) {
	if !statEnd.After(effectiveStart) {
		return nil, nil
	}

	loc := q.Location
	start := trafficDayStart(effectiveStart, loc)
	end := statEnd.In(loc)
	out := make([]TrafficDaily, 0, 32)
	for cursor := start; cursor.Before(end); cursor = cursor.AddDate(0, 0, 1) {
		dayEnd := cursor.AddDate(0, 0, 1).UTC()
		windowStart := maxTime(cursor.UTC(), effectiveStart)
		windowEnd := minTime(dayEnd, statEnd)
		if !windowEnd.After(windowStart) {
			continue
		}

		// fetchTrafficBuckets returns chronological buckets. Each belongs to at most one day.
		for len(rows) > 0 && rows[0].Bucket.Before(windowStart) {
			rows = rows[1:]
		}
		n := 0
		for n < len(rows) && rows[n].Bucket.Before(windowEnd) {
			n++
		}
		dayComplete := cycleComplete || !dayEnd.After(statEnd)
		stat, err := buildTrafficStat(rows[:n], windowStart, windowEnd, dayComplete, status, q.DirectionMode, q.UsageMode, q.P95Enabled)
		if err != nil {
			return nil, err
		}
		rows = rows[n:]
		out = append(out, TrafficDaily{
			ServerID:  q.ServerID,
			Iface:     normalizeTrafficIface(q.Iface),
			UsageMode: q.UsageMode,
			Start:     windowStart,
			End:       windowEnd,
			Stat:      stat,
		})
	}
	return out, nil
}

func trafficDayStart(t time.Time, loc *time.Location) time.Time {
	local := t.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}
