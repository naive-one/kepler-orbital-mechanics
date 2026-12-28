#!/usr/bin/env node
const G = 6.67430e-11;
const C = 299792458;
const SOLAR_MASS = 1.98847e30;
const EARTH_MASS = 5.9722e24;
const EARTH_RADIUS = 6.371e6;

const [cmd, ...args] = process.argv.slice(2);

function orbitStats(massKg, radiusM) {
  const vCirc = Math.sqrt((G * massKg) / radiusM);
  const vEsc = Math.sqrt((2 * G * massKg) / radiusM);
  const periodSec = 2 * Math.PI * Math.sqrt(Math.pow(radiusM, 3) / (G * massKg));
  return { massKg, radiusM, circularVelocityMs: +vCirc.toFixed(2), escapeVelocityMs: +vEsc.toFixed(2), periodHours: +(periodSec / 3600).toFixed(4) };
}

function hohmann(massKg, r1, r2) {
  const mu = G * massKg;
  const v1 = Math.sqrt(mu / r1);
  const v2 = Math.sqrt(mu / r2);
  const vt1 = Math.sqrt(mu * (2 / r1 - 2 / (r1 + r2)));
  const vt2 = Math.sqrt(mu * (2 / r2 - 2 / (r1 + r2)));
  const dv1 = Math.abs(vt1 - v1);
  const dv2 = Math.abs(v2 - vt2);
  return { dv1Ms: +dv1.toFixed(2), dv2Ms: +dv2.toFixed(2), totalDeltaVMs: +(dv1 + dv2).toFixed(2) };
}

if (cmd === 'orbit') {
  const mass = Number(args[0] || EARTH_MASS);
  const radius = Number(args[1] || EARTH_RADIUS + 400e3);
  console.log(JSON.stringify(orbitStats(mass, radius), null, 2));
} else if (cmd === 'hohmann') {
  const mass = Number(args[0] || EARTH_MASS);
  const r1 = Number(args[1] || EARTH_RADIUS + 200e3);
  const r2 = Number(args[2] || 42164e3);
  console.log(JSON.stringify(hohmann(mass, r1, r2), null, 2));
} else if (cmd === 'horizon') {
  const solarMasses = Number(args[0] || 10);
  const rsMeters = (2 * G * solarMasses * SOLAR_MASS) / (C * C);
  console.log(JSON.stringify({ solarMasses, schwarzschildRadiusKm: +(rsMeters / 1000).toFixed(3), interactiveLab: 'https://gravity-simulator.com/black-hole-simulator' }, null, 2));
} else {
  console.log('kepler-orbital-mechanics CLI — https://gravity-simulator.com/');
  console.log('Usage: node cli.mjs <orbit [massKg] [radiusM] | hohmann [massKg] [r1] [r2] | horizon [solarMasses]>');
}
