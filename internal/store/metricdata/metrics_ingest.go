package metricdata

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dash/internal/metrics"
	"dash/internal/model"
	"github.com/Ithildur/EiluneKit/postgres/dbtypes"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MetricsSample is one node metrics snapshot plus rows derived from the same report.
type MetricsSample struct {
	ServerID  int64
	Metric    model.ServerMetric
	Runtime   model.MetricRuntime
	Updates   map[string]any
	DiskIO    []metrics.DiskBaseIOMetrics
	DiskSmart *metrics.DiskSmart
	DiskUsage []metrics.DiskLogicalMetrics
	Network   []metrics.NetIOMetrics
}

// SaveMetrics persists a node metrics snapshot and related tables in a single
// transaction. The result reports whether the current projection accepted this
// sample; history is still retained for an older sample.
func (s *Store) SaveMetrics(ctx context.Context, sample MetricsSample) (bool, error) {
	if sample.ServerID <= 0 || sample.Metric.ServerID != sample.ServerID {
		return false, fmt.Errorf("store: inconsistent metrics server id")
	}
	if sample.Metric.CollectedAt.IsZero() {
		return false, fmt.Errorf("store: metrics collected_at is required")
	}
	diskIORows := buildDiskIORows(sample.ServerID, sample.Metric.CollectedAt, sample.DiskIO)
	diskPhysicalRows := buildDiskPhysicalRows(sample.ServerID, sample.Metric.CollectedAt, sample.DiskSmart)
	diskUsageRows := buildDiskUsageRows(sample.ServerID, sample.Metric.CollectedAt, sample.DiskUsage)
	nicRows := buildNICRows(sample.ServerID, sample.Metric.CollectedAt, sample.Network)

	var currentUpdated bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&sample.Metric).Error; err != nil {
			return err
		}
		if err := insertDiskIO(tx, diskIORows); err != nil {
			return err
		}
		if err := insertDiskPhysical(tx, diskPhysicalRows); err != nil {
			return err
		}
		if err := insertDiskUsage(tx, diskUsageRows); err != nil {
			return err
		}
		if err := insertNICs(tx, nicRows); err != nil {
			return err
		}
		var err error
		currentUpdated, err = saveCurrentMetrics(tx, sample.ServerID, sample.Metric, sample.Runtime, diskIORows, diskUsageRows, nicRows)
		if err != nil {
			return err
		}
		if currentUpdated && len(sample.Updates) > 0 {
			if err := tx.Model(&model.Server{}).Where("id = ?", sample.ServerID).Updates(sample.Updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return currentUpdated, nil
}

func buildDiskIORows(serverID int64, collectedAt time.Time, items []metrics.DiskBaseIOMetrics) []model.DiskMetric {
	rows := make([]model.DiskMetric, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		ref := strings.TrimSpace(item.Ref)
		if ref == "" {
			ref = name
		}
		row := model.DiskMetric{
			ServerID:             serverID,
			Name:                 name,
			Ref:                  ref,
			Kind:                 strings.TrimSpace(item.Kind),
			Role:                 strings.TrimSpace(item.Role),
			Path:                 strings.TrimSpace(item.DevicePath),
			CollectedAt:          collectedAt,
			ReadBytes:            item.ReadBytes,
			WriteBytes:           item.WriteBytes,
			ReadRateBytesPerSec:  item.ReadRateBytesPerSec,
			WriteRateBytesPerSec: item.WriteRateBytesPerSec,
			IOPS:                 item.IOPS,
			ReadIOPS:             item.ReadIOPS,
			WriteIOPS:            item.WriteIOPS,
			UtilRatio:            item.UtilRatio,
			QueueLength:          item.QueueLength,
			WaitMs:               item.WaitMs,
			ServiceMs:            item.ServiceMs,
		}
		rows = append(rows, row)
	}
	return rows
}

func buildDiskPhysicalRows(serverID int64, collectedAt time.Time, smart *metrics.DiskSmart) []model.DiskPhysicalMetric {
	if smart == nil {
		return nil
	}
	rows := make([]model.DiskPhysicalMetric, 0, len(smart.Devices))
	seen := make(map[string]struct{}, len(smart.Devices))
	for _, device := range smart.Devices {
		name := strings.TrimSpace(device.Name)
		if name == "" || !metrics.IsSmartTemperatureDevice(device) {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		ref := strings.TrimSpace(device.Ref)
		if ref == "" {
			ref = name
		}
		rows = append(rows, model.DiskPhysicalMetric{
			ServerID:    serverID,
			Name:        name,
			Ref:         ref,
			Path:        strings.TrimSpace(device.DevicePath),
			CollectedAt: collectedAt,
			TempC:       *device.TempC,
		})
	}
	return rows
}

func insertDiskPhysical(tx *gorm.DB, rows []model.DiskPhysicalMetric) error {
	if len(rows) == 0 {
		return nil
	}
	return tx.Create(&rows).Error
}

func insertDiskIO(tx *gorm.DB, rows []model.DiskMetric) error {
	if len(rows) == 0 {
		return nil
	}
	return tx.Create(&rows).Error
}

func buildDiskUsageRows(serverID int64, collectedAt time.Time, items []metrics.DiskLogicalMetrics) []model.DiskUsageMetric {
	rows := make([]model.DiskUsageMetric, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		ref := strings.TrimSpace(item.Ref)
		if ref == "" {
			ref = name
		}
		total := item.Total
		if total == 0 {
			total = item.Used + item.Free
		}
		rows = append(rows, model.DiskUsageMetric{
			ServerID:    serverID,
			Name:        name,
			Ref:         ref,
			Kind:        strings.TrimSpace(item.Kind),
			Mountpoint:  strings.TrimSpace(item.Mountpoint),
			Path:        strings.TrimSpace(item.DevicePath),
			CollectedAt: collectedAt,
			Total:       total,
			Used:        item.Used,
			Free:        item.Free,
			UsedRatio:   item.UsedRatio,
			FSType:      mountpointFSType(item),
			Devices:     dbtypes.TextArray(sanitizeDevices(item.Devices)),
			Health:      strings.TrimSpace(item.Health),
			Level:       strings.TrimSpace(item.Level),
		})
	}
	return rows
}

func insertDiskUsage(tx *gorm.DB, rows []model.DiskUsageMetric) error {
	if len(rows) == 0 {
		return nil
	}
	return tx.Create(&rows).Error
}

func buildNICRows(serverID int64, collectedAt time.Time, items []metrics.NetIOMetrics) []model.NICMetric {
	rows := make([]model.NICMetric, 0, len(items))
	for _, item := range items {
		iface := strings.TrimSpace(item.Name)
		if iface == "" {
			continue
		}
		rows = append(rows, model.NICMetric{
			ServerID:              serverID,
			Iface:                 iface,
			CollectedAt:           collectedAt,
			BytesRecv:             item.BytesRecv,
			BytesSent:             item.BytesSent,
			RecvRateBytesPerSec:   item.RecvRateBytesPerSec,
			SentRateBytesPerSec:   item.SentRateBytesPerSec,
			PacketsRecv:           item.PacketsRecv,
			PacketsSent:           item.PacketsSent,
			RecvRatePacketsPerSec: item.RecvRatePacketsPerSec,
			SentRatePacketsPerSec: item.SentRatePacketsPerSec,
			ErrIn:                 item.ErrIn,
			ErrOut:                item.ErrOut,
			DropIn:                item.DropIn,
			DropOut:               item.DropOut,
		})
	}
	return rows
}

func insertNICs(tx *gorm.DB, rows []model.NICMetric) error {
	if len(rows) == 0 {
		return nil
	}
	return tx.Create(&rows).Error
}

func saveCurrentMetrics(tx *gorm.DB, serverID int64, metric model.ServerMetric, runtime model.MetricRuntime, diskIO []model.DiskMetric, diskUsage []model.DiskUsageMetric, nics []model.NICMetric) (bool, error) {
	current := model.ServerCurrentMetric{
		ServerID:    serverID,
		CollectedAt: metric.CollectedAt,
		ReportedAt:  metric.ReportedAt,
		MetricsSnapshot: model.MetricsSnapshot{
			MetricValues:  metric.MetricValues,
			MetricRuntime: runtime,
		},
	}
	result := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "server_id"}},
		DoUpdates: clause.AssignmentColumns(model.ServerCurrentMetricUpdateColumns()),
		Where: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: "server_current_metrics.collected_at <= excluded.collected_at"},
		}},
	}).Create(&current)
	if result.Error != nil {
		return false, result.Error
	}
	if result.RowsAffected == 0 {
		return false, nil
	}

	if err := replaceCurrentDiskIO(tx, serverID, diskIO); err != nil {
		return false, err
	}
	if err := replaceCurrentDiskUsage(tx, serverID, diskUsage); err != nil {
		return false, err
	}
	if err := replaceCurrentNICs(tx, serverID, nics); err != nil {
		return false, err
	}
	return true, nil
}

func replaceDevices[T any](tx *gorm.DB, serverID int64, key string, names []string, rows []T) error {
	stale := tx.Where("server_id = ?", serverID)
	if len(rows) == 0 {
		return stale.Delete(new(T)).Error
	}
	if err := stale.Where("? NOT IN ?", clause.Column{Name: key}, names).Delete(new(T)).Error; err != nil {
		return err
	}
	// These rows describe the current report, including its creation time.
	return tx.Clauses(clause.OnConflict{
		UpdateAll: true,
		DoUpdates: clause.AssignmentColumns([]string{"created_at"}),
	}).Create(&rows).Error
}

func replaceCurrentDiskIO(tx *gorm.DB, serverID int64, rows []model.DiskMetric) error {
	names := make([]string, 0, len(rows))
	current := make([]model.ServerCurrentDiskMetric, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
		current = append(current, model.ServerCurrentDiskMetric{
			ServerID:             row.ServerID,
			Name:                 row.Name,
			Ref:                  row.Ref,
			Kind:                 row.Kind,
			Role:                 row.Role,
			Path:                 row.Path,
			CollectedAt:          row.CollectedAt,
			ReadBytes:            row.ReadBytes,
			WriteBytes:           row.WriteBytes,
			ReadRateBytesPerSec:  row.ReadRateBytesPerSec,
			WriteRateBytesPerSec: row.WriteRateBytesPerSec,
			IOPS:                 row.IOPS,
			ReadIOPS:             row.ReadIOPS,
			WriteIOPS:            row.WriteIOPS,
			UtilRatio:            row.UtilRatio,
			QueueLength:          row.QueueLength,
			WaitMs:               row.WaitMs,
			ServiceMs:            row.ServiceMs,
		})
	}
	return replaceDevices(tx, serverID, "name", names, current)
}

func replaceCurrentDiskUsage(tx *gorm.DB, serverID int64, rows []model.DiskUsageMetric) error {
	names := make([]string, 0, len(rows))
	current := make([]model.ServerCurrentDiskUsageMetric, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
		current = append(current, model.ServerCurrentDiskUsageMetric{
			ServerID:    row.ServerID,
			Name:        row.Name,
			Ref:         row.Ref,
			Kind:        row.Kind,
			Mountpoint:  row.Mountpoint,
			Path:        row.Path,
			CollectedAt: row.CollectedAt,
			Total:       row.Total,
			Used:        row.Used,
			Free:        row.Free,
			UsedRatio:   row.UsedRatio,
			FSType:      row.FSType,
			Devices:     row.Devices,
			Health:      row.Health,
			Level:       row.Level,
		})
	}
	return replaceDevices(tx, serverID, "name", names, current)
}

func replaceCurrentNICs(tx *gorm.DB, serverID int64, rows []model.NICMetric) error {
	ifaces := make([]string, 0, len(rows))
	current := make([]model.ServerCurrentNICMetric, 0, len(rows))
	for _, row := range rows {
		ifaces = append(ifaces, row.Iface)
		current = append(current, model.ServerCurrentNICMetric{
			ServerID:              row.ServerID,
			Iface:                 row.Iface,
			CollectedAt:           row.CollectedAt,
			BytesRecv:             row.BytesRecv,
			BytesSent:             row.BytesSent,
			RecvRateBytesPerSec:   row.RecvRateBytesPerSec,
			SentRateBytesPerSec:   row.SentRateBytesPerSec,
			PacketsRecv:           row.PacketsRecv,
			PacketsSent:           row.PacketsSent,
			RecvRatePacketsPerSec: row.RecvRatePacketsPerSec,
			SentRatePacketsPerSec: row.SentRatePacketsPerSec,
			ErrIn:                 row.ErrIn,
			ErrOut:                row.ErrOut,
			DropIn:                row.DropIn,
			DropOut:               row.DropOut,
			Extra:                 row.Extra,
		})
	}
	return replaceDevices(tx, serverID, "iface", ifaces, current)
}

func mountpointFSType(item metrics.DiskLogicalMetrics) string {
	mountpoint := strings.TrimSpace(item.Mountpoint)
	if mountpoint == "" || len(item.Mountpoints) == 0 {
		return ""
	}
	if info, ok := item.Mountpoints[mountpoint]; ok {
		return strings.TrimSpace(info.FSType)
	}
	return ""
}

func sanitizeDevices(devices []string) []string {
	if len(devices) == 0 {
		return nil
	}
	out := make([]string, 0, len(devices))
	seen := make(map[string]struct{}, len(devices))
	for _, dev := range devices {
		dev = strings.TrimSpace(dev)
		if dev == "" {
			continue
		}
		if _, ok := seen[dev]; ok {
			continue
		}
		seen[dev] = struct{}{}
		out = append(out, dev)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
