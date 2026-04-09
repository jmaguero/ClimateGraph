package mock_test

import (
	"testing"

	"github.com/jmaguero/climategraph/internal/mock"
)

func TestDeviceGeneratesReasonableValues(t *testing.T) {
	dev := mock.NewDevice("zone-abc-123")

	for i := range 10 {
		r := dev.Generate()

		if r.Temperature < 0 || r.Temperature > 50 {
			t.Errorf("iteration %d: temperature %.2f out of range [0, 50]", i, r.Temperature)
		}
		if r.Humidity < 0 || r.Humidity > 100 {
			t.Errorf("iteration %d: humidity %.2f out of range [0, 100]", i, r.Humidity)
		}
		if r.Co2 < 300 || r.Co2 > 5000 {
			t.Errorf("iteration %d: CO2 %.2f out of range [300, 5000]", i, r.Co2)
		}
		if r.LightIntensity < 0 {
			t.Errorf("iteration %d: lightIntensity %.2f is negative", i, r.LightIntensity)
		}
		if r.SoilMoisture < 0 || r.SoilMoisture > 100 {
			t.Errorf("iteration %d: soilMoisture %.2f out of range [0, 100]", i, r.SoilMoisture)
		}
	}
}

func TestDifferentZonesHaveDifferentBaselines(t *testing.T) {
	devA := mock.NewDevice("zone-aaa")
	devB := mock.NewDevice("zone-bbb")

	rA := devA.Generate()
	rB := devB.Generate()

	// Two different zones should not produce identical readings (baselines differ).
	if rA.Temperature == rB.Temperature &&
		rA.Humidity == rB.Humidity &&
		rA.Co2 == rB.Co2 {
		t.Error("expected different zones to produce different baseline readings")
	}
}

func TestCheckAlerts_HighTemperature(t *testing.T) {
	r := mock.Reading{
		Temperature:    40.0, // way above max (30°C)
		Humidity:       65.0,
		Co2:            700.0,
		LightIntensity: 4000.0,
		SoilMoisture:   50.0,
	}

	hints := mock.CheckAlerts(r, mock.DefaultThresholds)
	if len(hints) == 0 {
		t.Fatal("expected at least one alert hint for high temperature")
	}

	found := false
	for _, h := range hints {
		if h.Type == "TEMPERATURE" {
			found = true
			if h.Severity != "CRITICAL" && h.Severity != "HIGH" {
				t.Errorf("expected HIGH or CRITICAL severity for 40°C, got %s", h.Severity)
			}
		}
	}
	if !found {
		t.Error("expected a TEMPERATURE alert hint")
	}
}

func TestCheckAlerts_NormalReadings(t *testing.T) {
	r := mock.Reading{
		Temperature:    22.0,
		Humidity:       65.0,
		Co2:            700.0,
		LightIntensity: 4000.0,
		SoilMoisture:   50.0,
	}

	hints := mock.CheckAlerts(r, mock.DefaultThresholds)
	if len(hints) != 0 {
		t.Errorf("expected no alert hints for normal reading, got %d", len(hints))
	}
}
