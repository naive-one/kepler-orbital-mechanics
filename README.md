# kepler-orbital-mechanics

Zero-dependency Go library, Node.js CLI, and Model Context Protocol (MCP) server for Newtonian N-body orbital mechanics: Velocity-Verlet symplectic stepping, circular/escape velocity, Keplerian orbital period, two-burn Hohmann transfer delta-v, fluid Roche tidal limits, and Schwarzschild event horizon radii.

Built as an open-source technical companion to **[KeplerWell](https://gravity-simulator.com/)** — a pure-browser 60fps 3D WebGL2 gravity and orbital physics sandbox.

## Interactive Simulators & Guides

- [KeplerWell 3D Gravity Simulator Sandbox](https://gravity-simulator.com/) — Drag-to-slingshot launcher with 150-step trajectory previews and spacetime mesh
- [Black Hole Simulator](https://gravity-simulator.com/black-hole-simulator) — Gravitational lensing, accretion disk, and Roche-limit tidal disruption
- [Solar System Simulator](https://gravity-simulator.com/solar-system-simulator) — Scaled solar system with live solar mass perturbation controls
- [Asteroid Impact Simulator](https://gravity-simulator.com/asteroid-impact-simulator) — Impact velocity, angle, and crater energy modeling
- [Orbit & Hohmann Transfer Simulator](https://gravity-simulator.com/orbit-simulator) — Satellite launch and escape velocity lab
- [Three-Body Problem Simulator](https://gravity-simulator.com/three-body-problem-simulator) — Figure-8 choreography, Lagrange points, and chaotic triplets
- [Spacetime Fabric Simulator](https://gravity-simulator.com/spacetime-fabric-simulator) — Interactive deformable gravity well mesh
- [Orbital Mechanics Engineering Guide](https://gravity-simulator.com/orbital-mechanics-guide) & [Daily Orbit Challenge](https://gravity-simulator.com/daily-orbit-challenge)

## CLI Usage

```bash
node cli.mjs orbit 5.9722e24 6771000       # ISS 400 km LEO velocity & period
node cli.mjs hohmann 5.9722e24 6571000 42164000  # LEO -> GEO transfer delta-v
node cli.mjs horizon 10                    # 10 solar-mass Schwarzschild radius
```

## Go Library

```go
import "github.com/naive-one/kepler-orbital-mechanics"

vEsc := orbital.EscapeVelocity(orbital.EarthMassKg, orbital.EarthRadiusM)
_, _, dvTotal := orbital.HohmannDeltaV(orbital.EarthMassKg, 6.571e6, 42.164e6)
```

## MCP Server (stdio)

Run `node mcp-server.mjs` or register `mcp.json` in any MCP-compatible client to expose `calculate_orbit`, `hohmann_transfer`, and `black_hole_horizon`.

## Documentation & Reference Mirrors

- Static Reference: https://naive-one.github.io/kepler-orbital-mechanics/
- Go Package Docs: https://pkg.go.dev/github.com/naive-one/kepler-orbital-mechanics

## License

MIT License — see [LICENSE](LICENSE).
- Quick Reference (Telegraph): https://telegra.ph/Velocity-Verlet-N-Body-Integration-Roche-Limits--Orbital-Mechanics-Reference-12-28
- Engineering Blog (Mataroa): https://keplerwell.mataroa.blog/blog/building-a-60fps-symplectic-velocity-verlet-n-body-gravity-simulator-in-webgl2/

- Glama MCP listing: https://glama.ai/mcp/servers/naive-one/kepler-orbital-mechanics
- Read the Docs: https://kepler-orbital-mechanics.readthedocs.io/en/latest/
- Blogger engineering notes: https://keplerwell.blogspot.com/2026/12/symplectic-velocity-verlet-n-body.html
- Website Launches record: https://websitelaunches.com/site/gravity-simulator.com
