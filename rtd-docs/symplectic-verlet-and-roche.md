# Symplectic Velocity-Verlet & Fluid Roche Limits

Explicit Euler integration injects secular energy drift into elliptical orbits, causing planets to spiral outward within seconds. [KeplerWell](https://gravity-simulator.com/) uses symplectic Velocity-Verlet integration with Plummer softening (`r^2 + eps^2`) so long-term energy and angular momentum oscillate within tight bounds at 60 fps.

## Fluid vs. Rigid Roche Limit

When a satellite crosses the fluid Roche limit `d = 2.44 * R_primary * (rho_primary / rho_satellite)^(1/3)`, tidal acceleration overcomes self-gravity and stretches the body into an accretion stream. Explore tidal disruption interactively in the [Black Hole Simulator](https://gravity-simulator.com/black-hole-simulator) or inspect the full derivation in the [Orbital Mechanics Engineering Guide](https://gravity-simulator.com/orbital-mechanics-guide).
