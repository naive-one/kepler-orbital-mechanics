// Package orbital implements zero-dependency Newtonian N-body orbital mechanics
// calculations, symplectic Velocity-Verlet stepping, Keplerian periods, Hohmann
// transfer delta-v budgets, fluid Roche tidal disruption limits, and
// Schwarzschild event horizon radii.
//
// Companion open-source reference library for KeplerWell, a 60fps browser-based
// 3D gravity and orbital physics sandbox:
//
//   - Gravity Simulator Sandbox: https://gravity-simulator.com/
//   - Black Hole Lensing & Accretion Simulator: https://gravity-simulator.com/black-hole-simulator
//   - Solar System Perturbation Lab: https://gravity-simulator.com/solar-system-simulator
//   - Asteroid Impact Energy Simulator: https://gravity-simulator.com/asteroid-impact-simulator
//   - Satellite & Hohmann Orbit Simulator: https://gravity-simulator.com/orbit-simulator
//   - Three-Body Problem & Lagrange Presets: https://gravity-simulator.com/three-body-problem-simulator
//   - Spacetime Curvature Fabric Mesh: https://gravity-simulator.com/spacetime-fabric-simulator
//   - Orbital Mechanics Engineering Guide: https://gravity-simulator.com/orbital-mechanics-guide
package orbital

import "math"

const (
	// G is the Newtonian constant of gravitation in m^3 kg^-1 s^-2.
	G = 6.67430e-11
	// C is the speed of light in vacuum in m/s.
	C = 299792458.0
	// SolarMassKg is the nominal mass of the Sun in kilograms.
	SolarMassKg = 1.98847e30
	// EarthMassKg is the nominal mass of Earth in kilograms.
	EarthMassKg = 5.9722e24
	// EarthRadiusM is the mean radius of Earth in meters.
	EarthRadiusM = 6.371e6
)

// Body represents a point-mass body in 3D Cartesian coordinates (SI units).
type Body struct {
	Name   string
	Mass   float64
	X, Y, Z    float64
	VX, VY, VZ float64
}

// EscapeVelocity returns the parabolic escape speed (m/s) at radius r (m)
// from a central mass M (kg).
func EscapeVelocity(massKg, radiusM float64) float64 {
	if massKg <= 0 || radiusM <= 0 {
		return 0
	}
	return math.Sqrt(2 * G * massKg / radiusM)
}

// CircularOrbitVelocity returns the circular orbital speed (m/s) at radius r (m).
func CircularOrbitVelocity(massKg, radiusM float64) float64 {
	if massKg <= 0 || radiusM <= 0 {
		return 0
	}
	return math.Sqrt(G * massKg / radiusM)
}

// KeplerPeriod returns the orbital period (seconds) for a semi-major axis a (m)
// around a central mass M (kg).
func KeplerPeriod(massKg, semiMajorAxisM float64) float64 {
	if massKg <= 0 || semiMajorAxisM <= 0 {
		return 0
	}
	return 2 * math.Pi * math.Sqrt(math.Pow(semiMajorAxisM, 3)/(G*massKg))
}

// HohmannDeltaV returns the two impulse burns (dv1, dv2 in m/s) and total
// delta-v required to transfer between circular coplanar orbits r1 and r2 (m).
func HohmannDeltaV(massKg, r1, r2 float64) (dv1, dv2, total float64) {
	if massKg <= 0 || r1 <= 0 || r2 <= 0 {
		return 0, 0, 0
	}
	mu := G * massKg
	v1 := math.Sqrt(mu / r1)
	v2 := math.Sqrt(mu / r2)
	vTrans1 := math.Sqrt(mu * (2/r1 - 2/(r1+r2)))
	vTrans2 := math.Sqrt(mu * (2/r2 - 2/(r1+r2)))
	dv1 = math.Abs(vTrans1 - v1)
	dv2 = math.Abs(v2 - vTrans2)
	return dv1, dv2, dv1 + dv2
}

// FluidRocheLimit returns the fluid tidal disruption limit (m) for a satellite
// of density rhoSat orbiting a primary body of radius primaryR (m) and density rhoPri.
func FluidRocheLimit(primaryR, rhoPri, rhoSat float64) float64 {
	if primaryR <= 0 || rhoPri <= 0 || rhoSat <= 0 {
		return 0
	}
	return 2.44 * primaryR * math.Cbrt(rhoPri/rhoSat)
}

// SchwarzschildRadius returns the non-rotating black hole event horizon radius (m).
func SchwarzschildRadius(massKg float64) float64 {
	if massKg <= 0 {
		return 0
	}
	return 2 * G * massKg / (C * C)
}

// StepVelocityVerlet advances an N-body system by one symplectic time step dt (s)
// using Plummer softening epsilon (m) to prevent singular close encounters.
func StepVelocityVerlet(bodies []Body, dt, softeningM float64) {
	n := len(bodies)
	if n == 0 || dt == 0 {
		return
	}
	ax0 := make([]float64, n)
	ay0 := make([]float64, n)
	az0 := make([]float64, n)
	computeAccel(bodies, softeningM, ax0, ay0, az0)

	halfDt2 := 0.5 * dt * dt
	for i := range bodies {
		bodies[i].X += bodies[i].VX*dt + ax0[i]*halfDt2
		bodies[i].Y += bodies[i].VY*dt + ay0[i]*halfDt2
		bodies[i].Z += bodies[i].VZ*dt + az0[i]*halfDt2
	}

	ax1 := make([]float64, n)
	ay1 := make([]float64, n)
	az1 := make([]float64, n)
	computeAccel(bodies, softeningM, ax1, ay1, az1)

	halfDt := 0.5 * dt
	for i := range bodies {
		bodies[i].VX += (ax0[i] + ax1[i]) * halfDt
		bodies[i].VY += (ay0[i] + ay1[i]) * halfDt
		bodies[i].VZ += (az0[i] + az1[i]) * halfDt
	}
}

func computeAccel(bodies []Body, softeningM float64, ax, ay, az []float64) {
	eps2 := softeningM * softeningM
	n := len(bodies)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dx := bodies[j].X - bodies[i].X
			dy := bodies[j].Y - bodies[i].Y
			dz := bodies[j].Z - bodies[i].Z
			r2 := dx*dx + dy*dy + dz*dz + eps2
			invR3 := 1.0 / (r2 * math.Sqrt(r2))
			fi := G * bodies[j].Mass * invR3
			fj := G * bodies[i].Mass * invR3
			ax[i] += dx * fi
			ay[i] += dy * fi
			az[i] += dz * fi
			ax[j] -= dx * fj
			ay[j] -= dy * fj
			az[j] -= dz * fj
		}
	}
}
