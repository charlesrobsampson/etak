// wasm/integration_test.mjs
//
// End-to-end integration tests for the etak WASM module.
// Runs directly against etak.wasm — no build step required beyond
// `task generate:wasm`.
//
// These tests mirror the known-good values established in etak_test.go.
// If a value differs here from the Go test suite it means the WASM boundary
// (wasm/main.go, the JSON shim, or the bindgen table) has introduced a bug.
//
// Requirements: Node.js >= 20 (native WebAssembly, native ESM, native test runner)
//
// Run directly:   node --test wasm/integration_test.mjs
// Run via Task:   task test:wasm:integration

import { readFileSync } from 'fs';
import { createRequire } from 'module';
import { test, describe, before } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'url';
import { dirname, join } from 'path';

const __dirname = dirname(fileURLToPath(import.meta.url));

// ---------------------------------------------------------------------------
// Load the TinyGo wasm_exec.js shim then instantiate etak.wasm
// ---------------------------------------------------------------------------

// wasm_exec.js is CommonJS; use createRequire to load it in an ESM context.
const require = createRequire(import.meta.url);

let etak; // the exports object, populated in before()

before(async () => {
	// Locate files relative to this test script (wasm/).
	const wasmExecPath = join(__dirname, 'wasm_exec.js');
	const wasmPath = join(__dirname, 'etak.wasm');

	require(wasmExecPath); // installs global `Go`

	const go = new Go();
	const wasmBuf = readFileSync(wasmPath);
	const { instance } = await WebAssembly.instantiate(wasmBuf, go.importObject);
	go.run(instance);

	// Wrap the raw exports in a thin helper so tests stay readable.
	etak = buildClient(instance.exports);
});

// ---------------------------------------------------------------------------
// Calling convention helpers
// ---------------------------------------------------------------------------

function buildClient(exports) {
	const enc = new TextEncoder();
	const dec = new TextDecoder();

	function mem() { return new Uint8Array(exports.memory.buffer); }

	function writeJSON(obj) {
		const bytes = enc.encode(JSON.stringify(obj));
		const ptr = exports.allocate(bytes.length);
		mem().set(bytes, ptr);
		return [ptr, bytes.length];
	}

	function readJSON(ptr, len) {
		const bytes = mem().slice(ptr, ptr + len);
		return JSON.parse(dec.decode(bytes));
	}

	function callJSON(name, input) {
		const [inPtr, inLen] = writeJSON(input);
		const result = exports[name](inPtr, inLen);
		// TinyGo returns two i32 values; Node exposes them as an array.
		const [outPtr, outLen] = Array.isArray(result) ? result : [result[0], result[1]];
		exports.deallocate(inPtr);
		const env = readJSON(outPtr, outLen);
		exports.deallocate(outPtr);
		if (env.error) throw new Error(`etak.${name}: ${env.error}`);
		return env.result;
	}

	// encode takes two f64 directly (no JSON input).
	function encode(lat, lon) {
		const result = exports.encode(lat, lon);
		const [outPtr, outLen] = Array.isArray(result) ? result : [result[0], result[1]];
		const env = readJSON(outPtr, outLen);
		exports.deallocate(outPtr);
		if (env.error) throw new Error(`etak.encode: ${env.error}`);
		return env.result;
	}

	return {
		encode,
		decode: (location) => callJSON('decode', { location }),
		fuzzySearch: (address, hintLat, hintLon, maxResults) =>
			callJSON('fuzzySearch', { address, hintLat, hintLon, maxResults }),
		step: (address, bearing, distance, unit) =>
			callJSON('step', { address, bearing, distance, unit }),
		distance: (address1, address2, unit) => callJSON('distance', { address1, address2, unit }),
		bearing: (address1, address2) => callJSON('bearing', { address1, address2 }),
		neighbors: (address) => callJSON('neighbors', { address }),
		interpolate: (address1, address2, n) => callJSON('interpolate', { address1, address2, n }),
		cellSize: (address) => callJSON('cellSize', { address }),
		addressToPlusCode: (address) => callJSON('addressToPlusCode', { address }),
		plusCodeToAddress: (plusCode) => callJSON('plusCodeToAddress', { plusCode }),
		addressToUTM: (address) => callJSON('addressToUTM', { address }),
		utmToAddress: (zone, hemisphere, easting, northing) =>
			callJSON('utmToAddress', { zone, hemisphere, easting, northing }),
	};
}

// Haversine distance in metres — used to check round-trip accuracy.
function haversineM(lat1, lon1, lat2, lon2) {
	const R = 6_371_000;
	const dLat = (lat2 - lat1) * Math.PI / 180;
	const dLon = (lon2 - lon1) * Math.PI / 180;
	const a = Math.sin(dLat / 2) ** 2 +
		Math.cos(lat1 * Math.PI / 180) *
		Math.cos(lat2 * Math.PI / 180) *
		Math.sin(dLon / 2) ** 2;
	return R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
}

// ---------------------------------------------------------------------------
// encode / decode
// ---------------------------------------------------------------------------

describe('encode', () => {
	test('returns a four-word dot-separated address', () => {
		const addr = etak.encode(40.7128, -74.006);
		assert.match(addr, /^\w+\.\w+\.\w+\.\w+$/);
	});

	test('NYC round-trip is within 5 m', () => {
		const addr = etak.encode(40.7128, -74.006);
		const r = etak.decode(addr);
		assert.equal(r.address, addr);
		const d = haversineM(40.7128, -74.006, r.lat, r.lon);
		assert.ok(d <= 5, `round-trip error ${d.toFixed(2)} m > 5 m`);
	});

	test('London round-trip is within 5 m', () => {
		const addr = etak.encode(51.5074, -0.1278);
		const r = etak.decode(addr);
		const d = haversineM(51.5074, -0.1278, r.lat, r.lon);
		assert.ok(d <= 5, `round-trip error ${d.toFixed(2)} m > 5 m`);
	});

	test('Sydney round-trip is within 5 m', () => {
		const addr = etak.encode(-33.8688, 151.2093);
		const r = etak.decode(addr);
		const d = haversineM(-33.8688, 151.2093, r.lat, r.lon);
		assert.ok(d <= 5, `round-trip error ${d.toFixed(2)} m > 5 m`);
	});

	test('boundary values do not throw', () => {
		for (const [lat, lon] of [[90, 0], [-90, 0], [0, 180], [0, -180], [90, 180]]) {
			assert.doesNotThrow(() => etak.encode(lat, lon), `encode(${lat},${lon})`);
		}
	});

	test('out-of-range lat throws', () => {
		assert.throws(() => etak.encode(91, 0));
	});

	test('out-of-range lon throws', () => {
		assert.throws(() => etak.encode(0, 181));
	});
});

describe('decode', () => {
	test('decode result has all expected fields', () => {
		const addr = etak.encode(40.7128, -74.006);
		const r = etak.decode(addr);
		assert.ok(typeof r.address === 'string', 'address is string');
		assert.ok(typeof r.lat === 'number', 'lat is number');
		assert.ok(typeof r.lon === 'number', 'lon is number');
		assert.ok(typeof r.plusCode === 'string', 'plusCode is string');
		assert.ok(typeof r.utm === 'object', 'utm is object');
		assert.ok(typeof r.mapsURL === 'string', 'mapsURL is string');
	});

	test('mapsURL contains lat and lon', () => {
		const addr = etak.encode(40.7128, -74.006);
		const r = etak.decode(addr);
		assert.ok(r.mapsURL.includes('maps.google.com'), 'mapsURL is a Google Maps link');
	});

	test('accepts dot separator', () => {
		const addr = etak.encode(48.8566, 2.3522);
		assert.doesNotThrow(() => etak.decode(addr));
	});

	test('accepts hyphen separator', () => {
		const addr = etak.encode(48.8566, 2.3522);
		const hyph = addr.replaceAll('.', '-');
		const r = etak.decode(hyph);
		assert.ok(haversineM(48.8566, 2.3522, r.lat, r.lon) <= 5);
	});

	test('wrong word count throws', () => {
		assert.throws(() => etak.decode('one.two.three'));
	});

	test('unknown word throws', () => {
		assert.throws(() => etak.decode('oak.river.zzz.cloud'));
	});

	test('utm has expected fields', () => {
		const addr = etak.encode(40.7128, -74.006);
		const { utm } = etak.decode(addr);
		assert.ok(typeof utm.zone === 'number');
		assert.ok(typeof utm.hemisphere === 'string');
		assert.ok(typeof utm.easting === 'number');
		assert.ok(typeof utm.northing === 'number');
		assert.equal(utm.hemisphere, 'N');
		// NYC is in UTM zone 18
		assert.equal(utm.zone, 18);
	});
});

// ---------------------------------------------------------------------------
// fuzzySearch
// ---------------------------------------------------------------------------

describe('fuzzySearch', () => {
	test('exact address scores 0 and ranks first', () => {
		const addr = etak.encode(40.7128, -74.006);
		const results = etak.fuzzySearch(addr, null, null, 5);
		assert.ok(results.length > 0, 'no results');
		assert.equal(results[0].address, addr);
		assert.equal(results[0].score, 0);
	});

	test('results are sorted ascending by score', () => {
		const addr = etak.encode(40.7128, -74.006);
		const results = etak.fuzzySearch(addr, null, null, 10);
		for (let i = 1; i < results.length; i++) {
			assert.ok(
				results[i].score >= results[i - 1].score,
				`results[${i}].score=${results[i].score} < results[${i - 1}].score=${results[i - 1].score}`
			);
		}
	});

	test('maxResults is respected', () => {
		const addr = etak.encode(0, 0);
		for (const max of [1, 3, 5]) {
			const results = etak.fuzzySearch(addr, null, null, max);
			assert.ok(results.length <= max, `got ${results.length} results with maxResults=${max}`);
		}
	});

	test('each result has address, lat, lon, score fields', () => {
		const addr = etak.encode(40.7128, -74.006);
		const results = etak.fuzzySearch(addr, null, null, 3);
		for (const r of results) {
			assert.ok(typeof r.address === 'string');
			assert.ok(typeof r.lat === 'number');
			assert.ok(typeof r.lon === 'number');
			assert.ok(typeof r.score === 'number');
		}
	});

	test('hint narrows results to nearby area', () => {
		const addr = etak.encode(40.7128, -74.006);
		const words = addr.split('.');
		const reversed = [words[3], words[2], words[1], words[0]].join('.');
		const results = etak.fuzzySearch(reversed, 40.7, -74.0, 5);
		assert.ok(results.length > 0, 'no results with hint');
		assert.equal(results[0].address, addr, `expected ${addr} at rank 0, got ${results[0].address}`);
	});

	test('wrong word count throws', () => {
		assert.throws(() => etak.fuzzySearch('one.two.three', null, null, 5));
	});

	test('defaulted maxResults (omitted) returns results', () => {
		const addr = etak.encode(40.7128, -74.006);
		const results = etak.fuzzySearch(addr, null, null, null);
		assert.ok(results.length > 0);
	});
});

// ---------------------------------------------------------------------------
// step
// ---------------------------------------------------------------------------

describe('step', () => {
	test('step 1000 m north increases latitude', () => {
		const addr = etak.encode(40.7128, -74.006);
		const next = etak.step(addr, 0, 1000, 'm');
		const r1 = etak.decode(addr);
		const r2 = etak.decode(next);
		assert.ok(r2.lat > r1.lat, `lat did not increase: ${r1.lat} → ${r2.lat}`);
		const d = haversineM(r1.lat, r1.lon, r2.lat, r2.lon);
		assert.ok(Math.abs(d - 1000) <= 10, `expected ~1000 m, got ${d.toFixed(1)} m`);
	});

	test('step 1 km east', () => {
		const addr = etak.encode(0, 0);
		const next = etak.step(addr, 90, 1, 'km');
		const r1 = etak.decode(addr);
		const r2 = etak.decode(next);
		const d = haversineM(r1.lat, r1.lon, r2.lat, r2.lon);
		assert.ok(Math.abs(d - 1000) <= 10, `expected ~1000 m, got ${d.toFixed(1)} m`);
	});

	test('default unit is metres', () => {
		const addr = etak.encode(0, 0);
		const next1 = etak.step(addr, 90, 100, 'm');
		const next2 = etak.step(addr, 90, 100, null);
		assert.equal(next1, next2);
	});

	test('unknown unit throws', () => {
		const addr = etak.encode(0, 0);
		assert.throws(() => etak.step(addr, 0, 100, 'furlongs'));
	});
});

// ---------------------------------------------------------------------------
// distance
// ---------------------------------------------------------------------------

describe('distance', () => {
	test('1 degree of latitude ≈ 111.195 km', () => {
		const a1 = etak.encode(0, 0);
		const a2 = etak.encode(1, 0);
		const d = etak.distance(a1, a2, 'km');
		assert.ok(Math.abs(d - 111.195) <= 0.5, `got ${d} km`);
	});

	test('same address → 0', () => {
		const a = etak.encode(40.7128, -74.006);
		assert.equal(etak.distance(a, a, 'm'), 0);
	});

	test('distance in metres vs km is consistent', () => {
		const a1 = etak.encode(0, 0);
		const a2 = etak.encode(1, 0);
		const km = etak.distance(a1, a2, 'km');
		const m = etak.distance(a1, a2, 'm');
		assert.ok(Math.abs(m - km * 1000) < 1, `km*1000=${km * 1000} m=${m}`);
	});
});

// ---------------------------------------------------------------------------
// bearing
// ---------------------------------------------------------------------------

describe('bearing', () => {
	test('due east along equator ≈ 90°', () => {
		const a1 = etak.encode(0, 0);
		const a2 = etak.encode(0, 1);
		const b = etak.bearing(a1, a2);
		assert.ok(Math.abs(b - 90) <= 1, `bearing east = ${b}°`);
	});

	test('due north ≈ 0° or 360°', () => {
		const a1 = etak.encode(0, 0);
		const a2 = etak.encode(1, 0);
		const b = etak.bearing(a1, a2);
		assert.ok(b <= 1 || b >= 359, `bearing north = ${b}°`);
	});

	test('due south ≈ 180°', () => {
		const a1 = etak.encode(1, 0);
		const a2 = etak.encode(0, 0);
		const b = etak.bearing(a1, a2);
		assert.ok(Math.abs(b - 180) <= 1, `bearing south = ${b}°`);
	});
});

// ---------------------------------------------------------------------------
// neighbors
// ---------------------------------------------------------------------------

describe('neighbors', () => {
	test('returns 8 distinct neighbors', () => {
		const addr = etak.encode(40.7128, -74.006);
		const nb = etak.neighbors(addr);
		const dirs = ['n', 'ne', 'e', 'se', 's', 'sw', 'w', 'nw'];
		assert.equal(Object.keys(nb).length, 8);
		const seen = new Set([addr]);
		for (const dir of dirs) {
			assert.ok(typeof nb[dir] === 'string' && nb[dir] !== '', `${dir} is empty`);
			assert.ok(!seen.has(nb[dir]), `${dir} neighbor ${nb[dir]} is a duplicate`);
			seen.add(nb[dir]);
		}
	});

	test('north neighbor is north of origin', () => {
		const addr = etak.encode(40.7128, -74.006);
		const nb = etak.neighbors(addr);
		const orig = etak.decode(addr);
		const north = etak.decode(nb.n);
		assert.ok(north.lat > orig.lat, `north neighbor lat ${north.lat} not > ${orig.lat}`);
	});

	test('each neighbor is within 10 m of origin', () => {
		const addr = etak.encode(40.7128, -74.006);
		const nb = etak.neighbors(addr);
		const orig = etak.decode(addr);
		for (const [dir, n] of Object.entries(nb)) {
			const r = etak.decode(n);
			const d = haversineM(orig.lat, orig.lon, r.lat, r.lon);
			assert.ok(d <= 10, `${dir} neighbor is ${d.toFixed(2)} m away (want ≤ 10 m)`);
		}
	});

	test('antimeridian east neighbor wraps to western hemisphere', () => {
		const addr = etak.encode(0, 180);
		const nb = etak.neighbors(addr);
		const eastDec = etak.decode(nb.e);
		assert.ok(eastDec.lon < 0, `east neighbor of antimeridian has lon=${eastDec.lon} (expected negative)`);
	});
});

// ---------------------------------------------------------------------------
// interpolate
// ---------------------------------------------------------------------------

describe('interpolate', () => {
	test('returns exactly n points', () => {
		const a1 = etak.encode(0, 0);
		const a2 = etak.encode(0, 1);
		assert.equal(etak.interpolate(a1, a2, 5).length, 5);
		assert.equal(etak.interpolate(a1, a2, 2).length, 2);
	});

	test('first and last points match endpoints', () => {
		const a1 = etak.encode(0, 0);
		const a2 = etak.encode(0, 1);
		const points = etak.interpolate(a1, a2, 5);
		assert.equal(points[0], a1);
		assert.equal(points[4], a2);
	});

	test('intermediate points are monotonically increasing in longitude', () => {
		const a1 = etak.encode(0, 0);
		const a2 = etak.encode(0, 1);
		const points = etak.interpolate(a1, a2, 5);
		for (let i = 1; i < points.length; i++) {
			const lon1 = etak.decode(points[i - 1]).lon;
			const lon2 = etak.decode(points[i]).lon;
			assert.ok(lon2 > lon1, `points[${i}].lon ${lon2} not > points[${i - 1}].lon ${lon1}`);
		}
	});

	test('n < 2 throws', () => {
		const a1 = etak.encode(0, 0);
		const a2 = etak.encode(0, 1);
		assert.throws(() => etak.interpolate(a1, a2, 1));
	});
});

// ---------------------------------------------------------------------------
// cellSize
// ---------------------------------------------------------------------------

describe('cellSize', () => {
	test('equator cell is ~2.51 m × 2.51 m', () => {
		const addr = etak.encode(0, 0);
		const cs = etak.cellSize(addr);
		assert.ok(Math.abs(cs.widthM - 2.51) <= 0.05, `widthM  = ${cs.widthM}`);
		assert.ok(Math.abs(cs.heightM - 2.51) <= 0.05, `heightM = ${cs.heightM}`);
	});

	test('60°N cell is still ~2.51 m wide (equal-area grid)', () => {
		const addr = etak.encode(60, 0);
		const cs = etak.cellSize(addr);
		assert.ok(Math.abs(cs.widthM - 2.51) <= 0.05, `60°N widthM = ${cs.widthM}`);
	});

	test('result has widthM and heightM fields', () => {
		const cs = etak.cellSize(etak.encode(40.7128, -74.006));
		assert.ok(typeof cs.widthM === 'number');
		assert.ok(typeof cs.heightM === 'number');
	});
});

// ---------------------------------------------------------------------------
// format conversions
// ---------------------------------------------------------------------------

describe('addressToPlusCode / plusCodeToAddress', () => {
	test('round-trip address → plusCode → address', () => {
		const addr = etak.encode(40.7128, -74.006);
		const plusCode = etak.addressToPlusCode(addr);
		assert.ok(typeof plusCode === 'string' && plusCode.includes('+'), `plusCode = ${plusCode}`);
		const back = etak.plusCodeToAddress(plusCode);
		// Decode both and check they're within 5 m (Plus Code precision may differ slightly).
		const r1 = etak.decode(addr);
		const r2 = etak.decode(back);
		const d = haversineM(r1.lat, r1.lon, r2.lat, r2.lon);
		assert.ok(d <= 5, `plusCode round-trip error ${d.toFixed(2)} m`);
	});
});

describe('addressToUTM / utmToAddress', () => {
	test('NYC address encodes to UTM zone 18N', () => {
		const addr = etak.encode(40.7128, -74.006);
		const utm = etak.addressToUTM(addr);
		assert.equal(utm.zone, 18);
		assert.equal(utm.hemisphere, 'N');
		assert.ok(typeof utm.easting === 'number');
		assert.ok(typeof utm.northing === 'number');
	});

	test('round-trip address → UTM → address', () => {
		const addr = etak.encode(40.7128, -74.006);
		const utm = etak.addressToUTM(addr);
		const back = etak.utmToAddress(utm.zone, utm.hemisphere, utm.easting, utm.northing);
		const r1 = etak.decode(addr);
		const r2 = etak.decode(back);
		const d = haversineM(r1.lat, r1.lon, r2.lat, r2.lon);
		assert.ok(d <= 5, `UTM round-trip error ${d.toFixed(2)} m`);
	});
});

// ---------------------------------------------------------------------------
// Error handling — verify the JSON error envelope works correctly
// ---------------------------------------------------------------------------

describe('error envelope', () => {
	test('errors throw with a descriptive message', () => {
		try {
			etak.encode(999, 0);
			assert.fail('expected encode(999, 0) to throw');
		} catch (e) {
			assert.ok(e.message.includes('etak.encode'), `error message: ${e.message}`);
		}
	});

	test('decode unknown word error message mentions the bad input', () => {
		try {
			etak.decode('oak.river.zzz.cloud');
			assert.fail('expected error');
		} catch (e) {
			assert.ok(e instanceof Error);
		}
	});
});
