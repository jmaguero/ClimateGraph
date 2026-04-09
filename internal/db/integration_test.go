package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/jmaguero/climategraph/graph/model"
	"github.com/jmaguero/climategraph/internal/db"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// setupDB spins up a PostgreSQL container, runs migrations, and returns a
// repository ready to test against. It registers a cleanup to stop the
// container when the test ends.
func setupDB(t *testing.T) *db.Repository {
	t.Helper()
	ctx := context.Background()

	ctr, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("climategraph"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() {
		if err := ctr.Terminate(ctx); err != nil {
			t.Logf("terminate container: %v", err)
		}
	})

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}

	pool, err := db.Connect(dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := db.MigrateFromPath(dsn, "../../migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	return db.NewRepository(pool)
}

// ── Greenhouse ─────────────────────────────────────────────────────────────────

func TestCreateAndListGreenhouses(t *testing.T) {
	repo := setupDB(t)
	ctx := context.Background()

	g, err := repo.CreateGreenhouse(ctx, model.CreateGreenhouseInput{
		Name:     "Sunrise Farm",
		Location: "California, USA",
	})
	if err != nil {
		t.Fatalf("CreateGreenhouse: %v", err)
	}
	if g.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if g.Name != "Sunrise Farm" {
		t.Errorf("got name %q, want %q", g.Name, "Sunrise Farm")
	}

	list, err := repo.ListGreenhouses(ctx)
	if err != nil {
		t.Fatalf("ListGreenhouses: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("got %d greenhouses, want 1", len(list))
	}
}

func TestGetGreenhouse_NotFound(t *testing.T) {
	repo := setupDB(t)
	ctx := context.Background()

	g, err := repo.GetGreenhouse(ctx, "00000000-0000-0000-0000-000000000000")
	if err != nil {
		t.Fatalf("GetGreenhouse: %v", err)
	}
	if g != nil {
		t.Fatal("expected nil for non-existent greenhouse")
	}
}

// ── Zone ───────────────────────────────────────────────────────────────────────

func TestCreateZoneAndBatchLoad(t *testing.T) {
	repo := setupDB(t)
	ctx := context.Background()

	g, _ := repo.CreateGreenhouse(ctx, model.CreateGreenhouseInput{
		Name:     "GH Alpha",
		Location: "Test",
	})

	z, err := repo.CreateZone(ctx, model.CreateZoneInput{
		GreenhouseID: g.ID,
		Name:         "Tomato Block",
		Type:         model.ZoneTypeGrowing,
	})
	if err != nil {
		t.Fatalf("CreateZone: %v", err)
	}
	if z.ID == "" {
		t.Fatal("expected non-empty zone ID")
	}

	// Batch load zones for multiple greenhouse IDs.
	byID, err := repo.ListZonesByGreenhouseIDs(ctx, []string{g.ID})
	if err != nil {
		t.Fatalf("ListZonesByGreenhouseIDs: %v", err)
	}
	zones := byID[g.ID]
	if len(zones) != 1 {
		t.Errorf("got %d zones, want 1", len(zones))
	}
	if zones[0].Name != "Tomato Block" {
		t.Errorf("got zone name %q, want %q", zones[0].Name, "Tomato Block")
	}
}

// ── Crop ───────────────────────────────────────────────────────────────────────

func TestCreateCropAndBatchLoad(t *testing.T) {
	repo := setupDB(t)
	ctx := context.Background()

	g, _ := repo.CreateGreenhouse(ctx, model.CreateGreenhouseInput{Name: "GH", Location: "X"})
	z, _ := repo.CreateZone(ctx, model.CreateZoneInput{
		GreenhouseID: g.ID,
		Name:         "Zone A",
		Type:         model.ZoneTypeNursery,
	})

	planted := time.Now().UTC().Truncate(time.Second)
	crop, err := repo.CreateCrop(ctx, model.CreateCropInput{
		ZoneID:    z.ID,
		Name:      "Cherry Tomato",
		Species:   "Solanum lycopersicum",
		PlantedAt: planted,
	})
	if err != nil {
		t.Fatalf("CreateCrop: %v", err)
	}
	if crop.Status != model.CropStatusGrowing {
		t.Errorf("got status %s, want GROWING", crop.Status)
	}

	byZone, err := repo.ListCropsByZoneIDs(ctx, []string{z.ID})
	if err != nil {
		t.Fatalf("ListCropsByZoneIDs: %v", err)
	}
	if len(byZone[z.ID]) != 1 {
		t.Errorf("got %d crops, want 1", len(byZone[z.ID]))
	}
}

// ── Alert ──────────────────────────────────────────────────────────────────────

func TestAlertLifecycle(t *testing.T) {
	repo := setupDB(t)
	ctx := context.Background()

	g, _ := repo.CreateGreenhouse(ctx, model.CreateGreenhouseInput{Name: "GH", Location: "X"})
	z, _ := repo.CreateZone(ctx, model.CreateZoneInput{
		GreenhouseID: g.ID,
		Name:         "Zone B",
		Type:         model.ZoneTypeGrowing,
	})
	crop, _ := repo.CreateCrop(ctx, model.CreateCropInput{
		ZoneID:    z.ID,
		Name:      "Basil",
		Species:   "Ocimum basilicum",
		PlantedAt: time.Now().UTC(),
	})

	alert, err := repo.CreateAlert(ctx, model.CreateAlertInput{
		CropID:   crop.ID,
		Type:     model.AlertTypeTemperature,
		Severity: model.AlertSeverityHigh,
		Message:  "Temperature too high",
	})
	if err != nil {
		t.Fatalf("CreateAlert: %v", err)
	}
	if alert.Resolved {
		t.Fatal("new alert should not be resolved")
	}

	resolved, err := repo.ResolveAlert(ctx, alert.ID)
	if err != nil {
		t.Fatalf("ResolveAlert: %v", err)
	}
	if !resolved.Resolved {
		t.Fatal("alert should be resolved after ResolveAlert")
	}

	byID, err := repo.ListAlertsByCropIDs(ctx, []string{crop.ID})
	if err != nil {
		t.Fatalf("ListAlertsByCropIDs: %v", err)
	}
	if len(byID[crop.ID]) != 1 {
		t.Errorf("got %d alerts, want 1", len(byID[crop.ID]))
	}
}

// ── SensorReading ──────────────────────────────────────────────────────────────

func TestSensorReadingInsertAndQuery(t *testing.T) {
	repo := setupDB(t)
	ctx := context.Background()

	g, _ := repo.CreateGreenhouse(ctx, model.CreateGreenhouseInput{Name: "GH", Location: "X"})
	z, _ := repo.CreateZone(ctx, model.CreateZoneInput{
		GreenhouseID: g.ID,
		Name:         "Zone C",
		Type:         model.ZoneTypePropagation,
	})

	sr, err := repo.InsertSensorReading(ctx, z.ID, 23.5, 65.0, 800.0, 5000.0, 50.0)
	if err != nil {
		t.Fatalf("InsertSensorReading: %v", err)
	}
	if sr.Temperature != 23.5 {
		t.Errorf("got temperature %.1f, want 23.5", sr.Temperature)
	}

	readings, err := repo.ListSensorReadings(ctx, z.ID, 10)
	if err != nil {
		t.Fatalf("ListSensorReadings: %v", err)
	}
	if len(readings) != 1 {
		t.Errorf("got %d readings, want 1", len(readings))
	}

	latest, err := repo.LatestSensorReadingByZoneIDs(ctx, []string{z.ID})
	if err != nil {
		t.Fatalf("LatestSensorReadingByZoneIDs: %v", err)
	}
	if latest[z.ID] == nil {
		t.Fatal("expected latest reading, got nil")
	}
	if latest[z.ID].ID != sr.ID {
		t.Errorf("latest reading ID mismatch: got %s, want %s", latest[z.ID].ID, sr.ID)
	}
}
