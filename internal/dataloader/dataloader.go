// Package dataloader provides batched data loading to prevent N+1 queries.
// Each DataLoader collects keys from concurrent resolver calls and fetches
// them in a single SQL query.
package dataloader

import (
	"context"

	"github.com/graph-gophers/dataloader/v7"
	"github.com/jmaguero/climategraph/graph/model"
	"github.com/jmaguero/climategraph/internal/db"
)

// Loaders holds all DataLoader instances for a single request.
type Loaders struct {
	ZonesByGreenhouseID *dataloader.Loader[string, []*model.Zone]
	CropsByZoneID       *dataloader.Loader[string, []*model.Crop]
	AlertsByCropID      *dataloader.Loader[string, []*model.Alert]
	LatestReadingByZoneID *dataloader.Loader[string, *model.SensorReading]
}

// New creates a fresh set of DataLoaders backed by the given repository.
// Call this once per HTTP request.
func New(repo *db.Repository) *Loaders {
	return &Loaders{
		ZonesByGreenhouseID:   newZoneLoader(repo),
		CropsByZoneID:         newCropLoader(repo),
		AlertsByCropID:        newAlertLoader(repo),
		LatestReadingByZoneID: newReadingLoader(repo),
	}
}

// ── Zones ──────────────────────────────────────────────────────────────────────

func newZoneLoader(repo *db.Repository) *dataloader.Loader[string, []*model.Zone] {
	return dataloader.NewBatchedLoader(func(ctx context.Context, keys []string) []*dataloader.Result[[]*model.Zone] {
		byID, err := repo.ListZonesByGreenhouseIDs(ctx, keys)

		results := make([]*dataloader.Result[[]*model.Zone], len(keys))
		for i, k := range keys {
			if err != nil {
				results[i] = &dataloader.Result[[]*model.Zone]{Error: err}
				continue
			}
			zones := byID[k]
			if zones == nil {
				zones = []*model.Zone{}
			}
			results[i] = &dataloader.Result[[]*model.Zone]{Data: zones}
		}
		return results
	})
}

// ── Crops ──────────────────────────────────────────────────────────────────────

func newCropLoader(repo *db.Repository) *dataloader.Loader[string, []*model.Crop] {
	return dataloader.NewBatchedLoader(func(ctx context.Context, keys []string) []*dataloader.Result[[]*model.Crop] {
		byID, err := repo.ListCropsByZoneIDs(ctx, keys)

		results := make([]*dataloader.Result[[]*model.Crop], len(keys))
		for i, k := range keys {
			if err != nil {
				results[i] = &dataloader.Result[[]*model.Crop]{Error: err}
				continue
			}
			crops := byID[k]
			if crops == nil {
				crops = []*model.Crop{}
			}
			results[i] = &dataloader.Result[[]*model.Crop]{Data: crops}
		}
		return results
	})
}

// ── Alerts ─────────────────────────────────────────────────────────────────────

func newAlertLoader(repo *db.Repository) *dataloader.Loader[string, []*model.Alert] {
	return dataloader.NewBatchedLoader(func(ctx context.Context, keys []string) []*dataloader.Result[[]*model.Alert] {
		byID, err := repo.ListAlertsByCropIDs(ctx, keys)

		results := make([]*dataloader.Result[[]*model.Alert], len(keys))
		for i, k := range keys {
			if err != nil {
				results[i] = &dataloader.Result[[]*model.Alert]{Error: err}
				continue
			}
			alerts := byID[k]
			if alerts == nil {
				alerts = []*model.Alert{}
			}
			results[i] = &dataloader.Result[[]*model.Alert]{Data: alerts}
		}
		return results
	})
}

// ── SensorReadings ─────────────────────────────────────────────────────────────

func newReadingLoader(repo *db.Repository) *dataloader.Loader[string, *model.SensorReading] {
	return dataloader.NewBatchedLoader(func(ctx context.Context, keys []string) []*dataloader.Result[*model.SensorReading] {
		byID, err := repo.LatestSensorReadingByZoneIDs(ctx, keys)

		results := make([]*dataloader.Result[*model.SensorReading], len(keys))
		for i, k := range keys {
			if err != nil {
				results[i] = &dataloader.Result[*model.SensorReading]{Error: err}
				continue
			}
			results[i] = &dataloader.Result[*model.SensorReading]{Data: byID[k]}
		}
		return results
	})
}

// ── Context helpers ────────────────────────────────────────────────────────────

type contextKey struct{}

// WithLoaders attaches loaders to a context (call in HTTP middleware).
func WithLoaders(ctx context.Context, loaders *Loaders) context.Context {
	return context.WithValue(ctx, contextKey{}, loaders)
}

// FromContext retrieves loaders from the context.
func FromContext(ctx context.Context) *Loaders {
	return ctx.Value(contextKey{}).(*Loaders)
}
