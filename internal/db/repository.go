package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jmaguero/climategraph/graph/model"
)

// Repository wraps the connection pool and exposes data-access methods.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new Repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ── Greenhouses ────────────────────────────────────────────────────────────────

func (r *Repository) ListGreenhouses(ctx context.Context) ([]*model.Greenhouse, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, location, created_at FROM greenhouses ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list greenhouses: %w", err)
	}
	defer rows.Close()

	var out []*model.Greenhouse
	for rows.Next() {
		g := &model.Greenhouse{}
		if err := rows.Scan(&g.ID, &g.Name, &g.Location, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *Repository) GetGreenhouse(ctx context.Context, id string) (*model.Greenhouse, error) {
	g := &model.Greenhouse{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, location, created_at FROM greenhouses WHERE id = $1`, id).
		Scan(&g.ID, &g.Name, &g.Location, &g.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get greenhouse: %w", err)
	}
	return g, nil
}

func (r *Repository) CreateGreenhouse(ctx context.Context, input model.CreateGreenhouseInput) (*model.Greenhouse, error) {
	g := &model.Greenhouse{}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO greenhouses (name, location) VALUES ($1, $2)
		 RETURNING id, name, location, created_at`,
		input.Name, input.Location).
		Scan(&g.ID, &g.Name, &g.Location, &g.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create greenhouse: %w", err)
	}
	return g, nil
}

// ── Zones ──────────────────────────────────────────────────────────────────────

func (r *Repository) ListZonesByGreenhouse(ctx context.Context, greenhouseID string) ([]*model.Zone, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, type, greenhouse_id, created_at FROM zones
		 WHERE greenhouse_id = $1 ORDER BY created_at`, greenhouseID)
	if err != nil {
		return nil, fmt.Errorf("list zones: %w", err)
	}
	defer rows.Close()

	var out []*model.Zone
	for rows.Next() {
		z := &model.Zone{Greenhouse: &model.Greenhouse{}}
		if err := rows.Scan(&z.ID, &z.Name, &z.Type, &z.Greenhouse.ID, &z.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, z)
	}
	return out, rows.Err()
}

// ListZonesByGreenhouseIDs batch-loads zones for multiple greenhouse IDs (DataLoader).
func (r *Repository) ListZonesByGreenhouseIDs(ctx context.Context, ids []string) (map[string][]*model.Zone, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, type, greenhouse_id, created_at FROM zones
		 WHERE greenhouse_id = ANY($1) ORDER BY created_at`, ids)
	if err != nil {
		return nil, fmt.Errorf("batch list zones: %w", err)
	}
	defer rows.Close()

	result := make(map[string][]*model.Zone, len(ids))
	for rows.Next() {
		z := &model.Zone{Greenhouse: &model.Greenhouse{}}
		if err := rows.Scan(&z.ID, &z.Name, &z.Type, &z.Greenhouse.ID, &z.CreatedAt); err != nil {
			return nil, err
		}
		result[z.Greenhouse.ID] = append(result[z.Greenhouse.ID], z)
	}
	return result, rows.Err()
}

func (r *Repository) GetZone(ctx context.Context, id string) (*model.Zone, error) {
	z := &model.Zone{Greenhouse: &model.Greenhouse{}}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, type, greenhouse_id, created_at FROM zones WHERE id = $1`, id).
		Scan(&z.ID, &z.Name, &z.Type, &z.Greenhouse.ID, &z.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get zone: %w", err)
	}
	return z, nil
}

func (r *Repository) CreateZone(ctx context.Context, input model.CreateZoneInput) (*model.Zone, error) {
	z := &model.Zone{Greenhouse: &model.Greenhouse{ID: input.GreenhouseID}}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO zones (greenhouse_id, name, type) VALUES ($1, $2, $3)
		 RETURNING id, name, type, created_at`,
		input.GreenhouseID, input.Name, input.Type).
		Scan(&z.ID, &z.Name, &z.Type, &z.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create zone: %w", err)
	}
	return z, nil
}

// ── Crops ──────────────────────────────────────────────────────────────────────

func (r *Repository) ListCropsByZoneIDs(ctx context.Context, zoneIDs []string) (map[string][]*model.Crop, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, zone_id, name, species, planted_at, expected_harvest_at, status
		 FROM crops WHERE zone_id = ANY($1) ORDER BY planted_at`, zoneIDs)
	if err != nil {
		return nil, fmt.Errorf("batch list crops: %w", err)
	}
	defer rows.Close()

	result := make(map[string][]*model.Crop, len(zoneIDs))
	for rows.Next() {
		c := &model.Crop{Zone: &model.Zone{}}
		if err := rows.Scan(&c.ID, &c.Zone.ID, &c.Name, &c.Species,
			&c.PlantedAt, &c.ExpectedHarvestAt, &c.Status); err != nil {
			return nil, err
		}
		result[c.Zone.ID] = append(result[c.Zone.ID], c)
	}
	return result, rows.Err()
}

func (r *Repository) CreateCrop(ctx context.Context, input model.CreateCropInput) (*model.Crop, error) {
	c := &model.Crop{Zone: &model.Zone{ID: input.ZoneID}}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO crops (zone_id, name, species, planted_at, expected_harvest_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, name, species, planted_at, expected_harvest_at, status`,
		input.ZoneID, input.Name, input.Species, input.PlantedAt, input.ExpectedHarvestAt).
		Scan(&c.ID, &c.Name, &c.Species, &c.PlantedAt, &c.ExpectedHarvestAt, &c.Status)
	if err != nil {
		return nil, fmt.Errorf("create crop: %w", err)
	}
	return c, nil
}

// ── Alerts ─────────────────────────────────────────────────────────────────────

func (r *Repository) ListAlertsByCropIDs(ctx context.Context, cropIDs []string) (map[string][]*model.Alert, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, crop_id, type, severity, message, resolved, created_at
		 FROM alerts WHERE crop_id = ANY($1) ORDER BY created_at`, cropIDs)
	if err != nil {
		return nil, fmt.Errorf("batch list alerts: %w", err)
	}
	defer rows.Close()

	result := make(map[string][]*model.Alert, len(cropIDs))
	for rows.Next() {
		a := &model.Alert{Crop: &model.Crop{}}
		if err := rows.Scan(&a.ID, &a.Crop.ID, &a.Type, &a.Severity,
			&a.Message, &a.Resolved, &a.CreatedAt); err != nil {
			return nil, err
		}
		result[a.Crop.ID] = append(result[a.Crop.ID], a)
	}
	return result, rows.Err()
}

func (r *Repository) CreateAlert(ctx context.Context, input model.CreateAlertInput) (*model.Alert, error) {
	a := &model.Alert{Crop: &model.Crop{ID: input.CropID}}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO alerts (crop_id, type, severity, message)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, type, severity, message, resolved, created_at`,
		input.CropID, input.Type, input.Severity, input.Message).
		Scan(&a.ID, &a.Type, &a.Severity, &a.Message, &a.Resolved, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create alert: %w", err)
	}
	return a, nil
}

func (r *Repository) ResolveAlert(ctx context.Context, id string) (*model.Alert, error) {
	a := &model.Alert{Crop: &model.Crop{}}
	err := r.pool.QueryRow(ctx,
		`UPDATE alerts SET resolved = TRUE WHERE id = $1
		 RETURNING id, crop_id, type, severity, message, resolved, created_at`, id).
		Scan(&a.ID, &a.Crop.ID, &a.Type, &a.Severity, &a.Message, &a.Resolved, &a.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("alert %s not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("resolve alert: %w", err)
	}
	return a, nil
}

// ── SensorReadings ─────────────────────────────────────────────────────────────

func (r *Repository) ListSensorReadings(ctx context.Context, zoneID string, limit int) ([]*model.SensorReading, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, zone_id, temperature, humidity, co2, light_intensity, soil_moisture, recorded_at
		 FROM sensor_readings WHERE zone_id = $1
		 ORDER BY recorded_at DESC LIMIT $2`, zoneID, limit)
	if err != nil {
		return nil, fmt.Errorf("list sensor readings: %w", err)
	}
	defer rows.Close()

	var out []*model.SensorReading
	for rows.Next() {
		s := &model.SensorReading{}
		if err := rows.Scan(&s.ID, &s.ZoneID, &s.Temperature, &s.Humidity,
			&s.Co2, &s.LightIntensity, &s.SoilMoisture, &s.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) LatestSensorReadingByZoneIDs(ctx context.Context, zoneIDs []string) (map[string]*model.SensorReading, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (zone_id) id, zone_id, temperature, humidity, co2,
		        light_intensity, soil_moisture, recorded_at
		 FROM sensor_readings WHERE zone_id = ANY($1)
		 ORDER BY zone_id, recorded_at DESC`, zoneIDs)
	if err != nil {
		return nil, fmt.Errorf("latest readings: %w", err)
	}
	defer rows.Close()

	result := make(map[string]*model.SensorReading, len(zoneIDs))
	for rows.Next() {
		s := &model.SensorReading{}
		if err := rows.Scan(&s.ID, &s.ZoneID, &s.Temperature, &s.Humidity,
			&s.Co2, &s.LightIntensity, &s.SoilMoisture, &s.RecordedAt); err != nil {
			return nil, err
		}
		result[s.ZoneID] = s
	}
	return result, rows.Err()
}

func (r *Repository) InsertSensorReading(ctx context.Context, zoneID string,
	temp, humidity, co2, light, soil float64) (*model.SensorReading, error) {

	s := &model.SensorReading{ZoneID: zoneID}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO sensor_readings
		     (zone_id, temperature, humidity, co2, light_intensity, soil_moisture)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, zone_id, temperature, humidity, co2, light_intensity, soil_moisture, recorded_at`,
		zoneID, temp, humidity, co2, light, soil).
		Scan(&s.ID, &s.ZoneID, &s.Temperature, &s.Humidity,
			&s.Co2, &s.LightIntensity, &s.SoilMoisture, &s.RecordedAt)
	if err != nil {
		return nil, fmt.Errorf("insert sensor reading: %w", err)
	}
	return s, nil
}

// unused import guard
var _ = time.Now
