# ClimateGraph — Implementation Plan

## Overview
Go GraphQL backend (gqlgen) for greenhouse operations management.

Entity graph: **Greenhouse → Zone → Crop → Alert**
Plus: **SensorReading** (mock IoT device data per Zone)

## Tech Stack
- Go 1.24
- gqlgen (GraphQL server code-gen)
- pgx/v5 (PostgreSQL driver, no ORM)
- graph-gophers/dataloader/v7 (N+1 prevention)
- testcontainers-go (integration tests)
- golang-migrate (SQL migrations)

## Branch Strategy
| Branch | Feature |
|--------|---------|
| feat/project-setup | go mod, gqlgen bootstrap, dir structure |
| feat/schema | GraphQL schema definition |
| feat/database | PostgreSQL models, migrations, repository |
| feat/resolvers | GraphQL resolver implementations |
| feat/dataloader | DataLoader batching for zones/crops/alerts |
| feat/mock-device | Mock sensor readings service |
| feat/tests | testcontainers integration tests |

All feature branches merge into `claude/mock-device-integration-mI3vw`.

## Entity Model

### Greenhouse
- id, name, location, createdAt

### Zone
- id, greenhouse_id, name, type (GROWING/NURSERY/PROPAGATION), createdAt

### Crop
- id, zone_id, name, species, planted_at, expected_harvest_at, status (GROWING/HARVESTED/FAILED)

### Alert
- id, crop_id, type (TEMPERATURE/HUMIDITY/CO2/DISEASE/PEST), severity (LOW/MEDIUM/HIGH/CRITICAL), message, resolved, created_at

### SensorReading (mock device data)
- id, zone_id, temperature (°C), humidity (%), co2 (ppm), light_intensity (lux), soil_moisture (%), recorded_at

## GraphQL API

### Queries
- `greenhouses`: list all greenhouses
- `greenhouse(id)`: single greenhouse with zones → crops → alerts
- `sensorReadings(zoneId, limit)`: recent readings for a zone

### Mutations
- `createGreenhouse(input)`: add greenhouse
- `createZone(input)`: add zone
- `createCrop(input)`: add crop
- `createAlert(input)`: raise alert
- `resolveAlert(id)`: mark alert resolved
- `simulateSensorReading(zoneId)`: generate mock sensor data

## DataLoader Strategy
- Batch-load Zones by Greenhouse IDs
- Batch-load Crops by Zone IDs
- Batch-load Alerts by Crop IDs

## Mock Device
Generator produces realistic values with small random variance:
- Temperature: 18–28 °C (crop-type dependent)
- Humidity: 50–80 %
- CO2: 400–1200 ppm
- Light: 1000–10000 lux
- Soil moisture: 30–70 %

Alerts are auto-raised when readings breach thresholds.

## Progress Tracker
- [ ] Project setup (go mod, gqlgen, dirs)
- [ ] GraphQL schema
- [ ] Database layer (migrations + repo)
- [ ] Resolvers
- [ ] DataLoader
- [ ] Mock device service
- [ ] Integration tests
- [ ] Final review & push
