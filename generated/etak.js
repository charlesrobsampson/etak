// GENERATED FILE — do not edit by hand.
// Re-generate with: task generate:bindings
// Generated: 2026-04-22
//
// Typed JavaScript wrapper for the etak WASM module.
// Works in any environment that supports WebAssembly (browsers, Node >= 20,
// React Native with Hermes >= 0.84).
//
// Usage:
//   import { Etak } from './etak.js';
//   const etak = await Etak.load('/assets/etak.wasm', '/assets/wasm_exec.js');
//   const addr = etak.encode(40.7128, -74.006);

'use strict';

class EtakWasm {
  /** @type {WebAssembly.Instance} */
  #instance;
  /** @type {WebAssembly.Memory} */
  #memory;
  /** @type {object} */
  #exports;
  /** @type {Go} */
  #go;

  /** @private */
  constructor() {}

  /**
   * Load and instantiate the etak WASM module.
   * @param {string|URL} wasmUrl     - URL or path to etak.wasm
   * @param {string|URL} wasmExecUrl - URL or path to wasm_exec.js (TinyGo shim)
   * @returns {Promise<EtakWasm>}
   */
  static async load(wasmUrl, wasmExecUrl) {
    if (typeof Go === 'undefined') {
      if (typeof require !== 'undefined') {
        require(wasmExecUrl);
      } else {
        await import(wasmExecUrl);
      }
    }
    const self = new EtakWasm();
    self.#go   = new Go();
    let result;
    if (typeof fetch !== 'undefined') {
      result = await WebAssembly.instantiateStreaming(fetch(wasmUrl), self.#go.importObject);
    } else {
      const fs = await import('fs');
      const bytes = fs.readFileSync(wasmUrl);
      result = await WebAssembly.instantiate(bytes, self.#go.importObject);
    }
    self.#instance = result.instance;
    self.#exports  = result.instance.exports;
    self.#memory   = self.#exports.memory;
    self.#go.run(self.#instance);
    return self;
  }

  #enc = new TextEncoder();
  #dec = new TextDecoder();

  #writeJSON(obj) {
    const bytes = this.#enc.encode(JSON.stringify(obj));
    const ptr   = this.#exports.allocate(bytes.length);
    new Uint8Array(this.#memory.buffer).set(bytes, ptr);
    return [ptr, bytes.length];
  }

  #readJSON(ptr, length) {
    const bytes = new Uint8Array(this.#memory.buffer, ptr, length);
    return JSON.parse(this.#dec.decode(bytes));
  }

  #callJSON(exportName, input) {
    const [inPtr, inLen]   = this.#writeJSON(input);
    const [outPtr, outLen] = this.#exports[exportName](inPtr, inLen);
    this.#exports.deallocate(inPtr);
    const envelope = this.#readJSON(outPtr, outLen);
    this.#exports.deallocate(outPtr);
    if (envelope.error) throw new Error('etak.' + exportName + ': ' + envelope.error);
    return envelope.result;
  }

  #callEncode(lat, lon) {
    const [outPtr, outLen] = this.#exports.encode(lat, lon);
    const envelope = this.#readJSON(outPtr, outLen);
    this.#exports.deallocate(outPtr);
    if (envelope.error) throw new Error('etak.encode: ' + envelope.error);
    return envelope.result;
  }
}

export class Etak {
  /** @type {EtakWasm} */
  #wasm;

  /** @private */
  constructor(wasm) { this.#wasm = wasm; }

  /**
   * @param {string|URL} wasmUrl
   * @param {string|URL} wasmExecUrl
   * @returns {Promise<Etak>}
   */
  static async load(wasmUrl, wasmExecUrl) {
    return new Etak(await EtakWasm.load(wasmUrl, wasmExecUrl));
  }

  /**
   * Converts a latitude and longitude to a 4-word etak address.
   * @param {number} lat
   * @param {number} lon
   * @returns {string }
   */
  encode(lat, lon, ) {
    return this.#wasm.#callEncode(lat, lon, );
  }

  /**
   * Converts any supported location format (etak address, Plus Code, UTM, or lat/lon) to a canonical etak address plus lat/lon, Plus Code, UTM, and a Google Maps URL.
   * @param {string} location etak address, Plus Code, UTM, or 'lat,lon'
   * @returns {DecodeResult }
   */
  decode(location: string) {
    return this.#wasm.#callJSON('decode', { location,  });
  }

  /**
   * Returns up to maxResults candidate locations for a possibly garbled 4-word address. Tolerates wrong word order, phonetically similar words, and edit-distance errors.
   * @param {string} address possibly garbled 4-word address
   * @param {number} hintLat (optional) optional latitude hint to narrow results
   * @param {number} hintLon (optional) optional longitude hint to narrow results
   * @param {number} maxResults (optional) maximum results to return (default 5)
   * @returns {FuzzyResult[] }
   */
  fuzzySearch(address: string, hintLat?: number, hintLon?: number, maxResults?: number) {
    return this.#wasm.#callJSON('fuzzySearch', { address, hintLat, hintLon, maxResults,  });
  }

  /**
   * Returns the etak address reached by travelling a given distance in a given bearing from the source address.
   * @param {string} address starting etak address
   * @param {number} bearing compass bearing in degrees (0 = north, 90 = east)
   * @param {number} distance distance to travel
   * @param {string} unit (optional) distance unit: m (default), km, ft, yd, mi, nm
   * @returns {string }
   */
  step(address: string, bearing: number, distance: number, unit?: string) {
    return this.#wasm.#callJSON('step', { address, bearing, distance, unit,  });
  }

  /**
   * Returns the great-circle distance between two etak addresses.
   * @param {string} address1 first etak address
   * @param {string} address2 second etak address
   * @param {string} unit (optional) distance unit: m (default), km, ft, yd, mi, nm
   * @returns {number }
   */
  distance(address1: string, address2: string, unit?: string) {
    return this.#wasm.#callJSON('distance', { address1, address2, unit,  });
  }

  /**
   * Returns the compass bearing in degrees (0 = north) from address1 to address2.
   * @param {string} address1 source etak address
   * @param {string} address2 destination etak address
   * @returns {number }
   */
  bearing(address1: string, address2: string) {
    return this.#wasm.#callJSON('bearing', { address1, address2,  });
  }

  /**
   * Returns the 8 adjacent grid cells (N, NE, E, SE, S, SW, W, NW) for the given address.
   * @param {string} address etak address
   * @returns {Neighbors }
   */
  neighbors(address: string) {
    return this.#wasm.#callJSON('neighbors', { address,  });
  }

  /**
   * Returns n evenly-spaced etak addresses along the great-circle path between address1 and address2, inclusive of both endpoints.
   * @param {string} address1 start etak address
   * @param {string} address2 end etak address
   * @param {number} n number of points including endpoints
   * @returns {string[] }
   */
  interpolate(address1: string, address2: string, n: number) {
    return this.#wasm.#callJSON('interpolate', { address1, address2, n,  });
  }

  /**
   * Returns the approximate ground dimensions in metres of the grid cell for the given address.
   * @param {string} address etak address
   * @returns {CellSize }
   */
  cellSize(address: string) {
    return this.#wasm.#callJSON('cellSize', { address,  });
  }

  /**
   * Converts an etak address to a Plus Code (Open Location Code).
   * @param {string} address etak address
   * @returns {string }
   */
  addressToPlusCode(address: string) {
    return this.#wasm.#callJSON('addressToPlusCode', { address,  });
  }

  /**
   * Converts a Plus Code (Open Location Code) to an etak address.
   * @param {string} plusCode Plus Code e.g. '87G7PX7V+4J'
   * @returns {string }
   */
  plusCodeToAddress(plusCode: string) {
    return this.#wasm.#callJSON('plusCodeToAddress', { plusCode,  });
  }

  /**
   * Converts an etak address to a UTM coordinate.
   * @param {string} address etak address
   * @returns {UTMCoord }
   */
  addressToUTM(address: string) {
    return this.#wasm.#callJSON('addressToUTM', { address,  });
  }

  /**
   * Converts a UTM coordinate to an etak address.
   * @param {number} zone UTM zone number
   * @param {string} hemisphere 'N' or 'S'
   * @param {number} easting easting in metres
   * @param {number} northing northing in metres
   * @returns {string }
   */
  utmToAddress(zone: number, hemisphere: string, easting: number, northing: number) {
    return this.#wasm.#callJSON('utmToAddress', { zone, hemisphere, easting, northing,  });
  }

}
