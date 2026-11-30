package store

import (
	"context"
	"time"

	"dash/internal/notify"
	alertstore "dash/internal/store/alert"
	"dash/internal/store/frontcache"
	"dash/internal/store/frontprojection"
	"dash/internal/store/metricdata"
	"dash/internal/store/mtlogin"
	"dash/internal/store/node"
	"dash/internal/store/system"
	"dash/internal/store/traffic"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Stores is the application store wiring. Leaf code should depend on the
// specific store it needs, not on this aggregate.
type Stores struct {
	db      *gorm.DB
	Traffic *traffic.Store
	Metric  *metricdata.Store
	Front   *frontcache.Store
	Alert   *alertstore.Store
	Node    *node.Store
	System  *system.Store
	MTLogin *mtlogin.Store
}

// New wires concrete stores from application dependencies. Nil Redis selects
// the in-memory cache.
func New(
	db *gorm.DB,
	redisClient *redis.Client,
	trafficLoc *time.Location,
	configCipher *notify.ConfigCipher,
) *Stores {
	projection := frontprojection.New()
	front := frontcache.New(db, redisClient, projection)
	alert := alertstore.New(db, configCipher)

	return &Stores{
		db:      db,
		Traffic: traffic.New(db),
		Metric:  metricdata.New(db),
		Front:   front,
		Alert:   alert,
		Node:    node.New(db, redisClient, front, projection, trafficLoc),
		System:  system.New(db),
		MTLogin: mtlogin.New(),
	}
}

func (s *Stores) PatchAdminSettings(ctx context.Context, mode *metricdata.HistoryGuestAccessMode, patch system.SettingsPatch) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if mode != nil {
			if err := metricdata.New(tx).SetHistoryGuestAccessMode(ctx, *mode); err != nil {
				return err
			}
		}
		return system.New(tx).PatchSettings(ctx, patch)
	})
}
