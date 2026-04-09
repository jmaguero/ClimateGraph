// Package mock provides a simulated IoT sensor device that generates realistic
// greenhouse readings without requiring real hardware.
package mock

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/jmaguero/climategraph/graph/model"
)

// Thresholds define the alert boundaries for each sensor metric.
type Thresholds struct {
	TempMin  float64
	TempMax  float64
	HumMin   float64
	HumMax   float64
	Co2Max   float64
	SoilMin  float64
}

// DefaultThresholds are typical values for vegetable crops.
var DefaultThresholds = Thresholds{
	TempMin: 15.0,
	TempMax: 30.0,
	HumMin:  45.0,
	HumMax:  85.0,
	Co2Max:  1500.0,
	SoilMin: 25.0,
}

// Reading holds a single simulated sensor snapshot.
type Reading struct {
	Temperature    float64
	Humidity       float64
	Co2            float64
	LightIntensity float64
	SoilMoisture   float64
}

// Device simulates a zone's IoT sensor array.
type Device struct {
	// baseline values drift slowly over time to appear realistic.
	baseTmp  float64
	baseHum  float64
	baseCo2  float64
	baseLight float64
	baseSoil float64

	seed int64
}

// NewDevice creates a simulated device whose baselines are deterministic for a
// given zone ID string (so the same zone always produces plausible ranges).
func NewDevice(zoneID string) *Device {
	// Use a simple hash of the zone ID to seed unique-but-stable baselines.
	h := fnvHash(zoneID)
	rng := rand.New(rand.NewPCG(h, h^0xdeadbeef))

	return &Device{
		baseTmp:   20.0 + rng.Float64()*8.0,  // 20–28 °C
		baseHum:   55.0 + rng.Float64()*20.0, // 55–75 %
		baseCo2:   600.0 + rng.Float64()*400, // 600–1000 ppm
		baseLight: 3000 + rng.Float64()*5000, // 3000–8000 lux
		baseSoil:  40.0 + rng.Float64()*25.0, // 40–65 %
		seed:      int64(h),
	}
}

// Generate produces a new sensor reading. The values jitter around the device's
// baseline and follow a diurnal (time-of-day) light cycle.
func (d *Device) Generate() Reading {
	jitter := func(base, pct float64) float64 {
		noise := (rand.Float64()*2 - 1) * base * pct
		return round2(base + noise)
	}

	// Light follows a sine curve peaking at midday.
	hour := float64(time.Now().Hour()) + float64(time.Now().Minute())/60.0
	lightFactor := math.Max(0, math.Sin(math.Pi*(hour-6)/12)) // 0 at 06:00 & 18:00
	light := round2(d.baseLight * lightFactor * (0.9 + rand.Float64()*0.2))

	return Reading{
		Temperature:    jitter(d.baseTmp, 0.05),
		Humidity:       clamp(jitter(d.baseHum, 0.08), 0, 100),
		Co2:            clamp(jitter(d.baseCo2, 0.10), 300, 5000),
		LightIntensity: math.Max(0, light),
		SoilMoisture:   clamp(jitter(d.baseSoil, 0.06), 0, 100),
	}
}

// CheckAlerts returns any threshold violations for the reading.
// Each violation maps to an (AlertType, AlertSeverity, message) triple.
type AlertHint struct {
	Type     model.AlertType
	Severity model.AlertSeverity
	Message  string
}

func CheckAlerts(r Reading, t Thresholds) []AlertHint {
	var hints []AlertHint

	if r.Temperature < t.TempMin {
		hints = append(hints, AlertHint{
			Type:     model.AlertTypeTemperature,
			Severity: severityByGap(t.TempMin-r.Temperature, 3, 7),
			Message:  fmt.Sprintf("Temperature %.1f°C is below minimum %.1f°C", r.Temperature, t.TempMin),
		})
	} else if r.Temperature > t.TempMax {
		hints = append(hints, AlertHint{
			Type:     model.AlertTypeTemperature,
			Severity: severityByGap(r.Temperature-t.TempMax, 3, 7),
			Message:  fmt.Sprintf("Temperature %.1f°C exceeds maximum %.1f°C", r.Temperature, t.TempMax),
		})
	}

	if r.Humidity < t.HumMin {
		hints = append(hints, AlertHint{
			Type:     model.AlertTypeHumidity,
			Severity: severityByGap(t.HumMin-r.Humidity, 10, 20),
			Message:  fmt.Sprintf("Humidity %.1f%% is below minimum %.1f%%", r.Humidity, t.HumMin),
		})
	} else if r.Humidity > t.HumMax {
		hints = append(hints, AlertHint{
			Type:     model.AlertTypeHumidity,
			Severity: severityByGap(r.Humidity-t.HumMax, 10, 20),
			Message:  fmt.Sprintf("Humidity %.1f%% exceeds maximum %.1f%%", r.Humidity, t.HumMax),
		})
	}

	if r.Co2 > t.Co2Max {
		hints = append(hints, AlertHint{
			Type:     model.AlertTypeCo2,
			Severity: severityByGap(r.Co2-t.Co2Max, 200, 500),
			Message:  fmt.Sprintf("CO₂ %.0fppm exceeds maximum %.0fppm", r.Co2, t.Co2Max),
		})
	}

	if r.SoilMoisture < t.SoilMin {
		hints = append(hints, AlertHint{
			Type:     model.AlertTypeHumidity,
			Severity: severityByGap(t.SoilMin-r.SoilMoisture, 10, 20),
			Message:  fmt.Sprintf("Soil moisture %.1f%% is below minimum %.1f%%", r.SoilMoisture, t.SoilMin),
		})
	}

	return hints
}

// ── helpers ────────────────────────────────────────────────────────────────────

func severityByGap(gap, medThresh, highThresh float64) model.AlertSeverity {
	switch {
	case gap >= highThresh:
		return model.AlertSeverityCritical
	case gap >= medThresh:
		return model.AlertSeverityHigh
	default:
		return model.AlertSeverityMedium
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// fnvHash produces a stable uint64 from a string (FNV-1a).
func fnvHash(s string) uint64 {
	const (
		offset = 14695981039346656037
		prime  = 1099511628211
	)
	h := uint64(offset)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime
	}
	return h
}
