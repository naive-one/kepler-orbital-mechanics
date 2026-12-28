#!/usr/bin/env node
import readline from 'node:readline';

const G = 6.67430e-11;
const C = 299792458;
const SOLAR_MASS = 1.98847e30;

const TOOLS = [
  {
    name: 'calculate_orbit',
    description: 'Compute circular orbital speed, escape velocity, and Keplerian period for a given central mass (kg) and radius (m).',
    inputSchema: {
      type: 'object',
      properties: {
        mass_kg: { type: 'number', description: 'Central body mass in kg (Earth = 5.9722e24, Sun = 1.98847e30)' },
        radius_m: { type: 'number', description: 'Orbital radius from center in meters' }
      },
      required: ['mass_kg', 'radius_m']
    }
  },
  {
    name: 'hohmann_transfer',
    description: 'Compute two-burn Hohmann transfer delta-v between circular orbits r1 and r2 (meters).',
    inputSchema: {
      type: 'object',
      properties: {
        mass_kg: { type: 'number' },
        r1_m: { type: 'number' },
        r2_m: { type: 'number' }
      },
      required: ['mass_kg', 'r1_m', 'r2_m']
    }
  },
  {
    name: 'black_hole_horizon',
    description: 'Calculate Schwarzschild event horizon radius and photon sphere for a black hole mass in solar masses.',
    inputSchema: {
      type: 'object',
      properties: {
        solar_masses: { type: 'number' }
      },
      required: ['solar_masses']
    }
  }
];

const rl = readline.createInterface({ input: process.stdin, terminal: false });
function send(msg) { process.stdout.write(JSON.stringify(msg) + '\n'); }

rl.on('line', (line) => {
  if (!line.trim()) return;
  let req;
  try { req = JSON.parse(line); } catch { return; }
  const { id, method, params } = req;
  if (method === 'initialize') {
    return send({ jsonrpc: '2.0', id, result: { protocolVersion: '2024-11-05', capabilities: { tools: {} }, serverInfo: { name: 'kepler-orbital-mechanics', version: '0.1.0' } } });
  }
  if (method === 'tools/list') {
    return send({ jsonrpc: '2.0', id, result: { tools: TOOLS } });
  }
  if (method === 'tools/call') {
    const { name, arguments: a = {} } = params || {};
    let out;
    if (name === 'calculate_orbit') {
      const m = Number(a.mass_kg), r = Number(a.radius_m);
      out = {
        circular_velocity_ms: +(Math.sqrt((G * m) / r)).toFixed(2),
        escape_velocity_ms: +(Math.sqrt((2 * G * m) / r)).toFixed(2),
        orbital_period_s: +(2 * Math.PI * Math.sqrt(Math.pow(r, 3) / (G * m))).toFixed(2),
        simulator: 'https://gravity-simulator.com/orbit-simulator'
      };
    } else if (name === 'hohmann_transfer') {
      const mu = G * Number(a.mass_kg), r1 = Number(a.r1_m), r2 = Number(a.r2_m);
      const dv1 = Math.abs(Math.sqrt(mu * (2 / r1 - 2 / (r1 + r2))) - Math.sqrt(mu / r1));
      const dv2 = Math.abs(Math.sqrt(mu / r2) - Math.sqrt(mu * (2 / r2 - 2 / (r1 + r2))));
      out = { dv1_ms: +dv1.toFixed(2), dv2_ms: +dv2.toFixed(2), total_dv_ms: +(dv1 + dv2).toFixed(2), simulator: 'https://gravity-simulator.com/orbit-simulator' };
    } else if (name === 'black_hole_horizon') {
      const sm = Number(a.solar_masses);
      const rsKm = (2 * G * sm * SOLAR_MASS) / (C * C) / 1000;
      out = { solar_masses: sm, schwarzschild_radius_km: +rsKm.toFixed(3), photon_sphere_km: +(rsKm * 1.5).toFixed(3), simulator: 'https://gravity-simulator.com/black-hole-simulator' };
    } else {
      return send({ jsonrpc: '2.0', id, error: { code: -32601, message: 'Unknown tool' } });
    }
    return send({ jsonrpc: '2.0', id, result: { content: [{ type: 'text', text: JSON.stringify(out, null, 2) }] } });
  }
});
