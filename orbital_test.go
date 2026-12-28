package orbital

import (
	"math"
	"testing"
)

func TestEarthEscapeVelocity(t *testing.T) {
	v := EscapeVelocity(EarthMassKg, EarthRadiusM)
	if math.Abs(v-11186) > 50 {
		t.Fatalf("expected ~11186 m/s, got %.2f", v)
	}
}

func TestSolarSchwarzschildRadius(t *testing.T) {
	rs := SchwarzschildRadius(SolarMassKg)
	if math.Abs(rs-2953.25) > 5 {
		t.Fatalf("expected ~2953 m, got %.2f", rs)
	}
}

func TestHohmannLEOToGEO(t *testing.T) {
	r1 := EarthRadiusM + 200e3
	r2 := 42164e3
	_, _, total := HohmannDeltaV(EarthMassKg, r1, r2)
	if total < 3800 || total > 4100 {
		t.Fatalf("unexpected LEO->GEO delta-v: %.2f m/s", total)
	}
}
