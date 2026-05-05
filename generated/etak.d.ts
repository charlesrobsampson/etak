// GENERATED FILE — do not edit by hand.
// Re-generate with: task generate:bindings
// Generated: 2026-04-22

export interface DecodeResult {
  address:  string;
  lat:      number;
  lon:      number;
  plusCode: string;
  utm:      UTMCoord;
  mapsURL:  string;
}

export interface FuzzyResult {
  address: string;
  lat:     number;
  lon:     number;
  score:   number;
}

export interface Neighbors {
  n:  string;
  ne: string;
  e:  string;
  se: string;
  s:  string;
  sw: string;
  w:  string;
  nw: string;
}

export interface CellSize {
  widthM:  number;
  heightM: number;
}

export interface UTMCoord {
  zone:       number;
  hemisphere: string;
  easting:    number;
  northing:   number;
}

export declare class Etak {
  static load(wasmUrl: string | URL, wasmExecUrl: string | URL): Promise<Etak>;

  /**
   * Converts a latitude and longitude to a 4-word etak address.

   */
  encode(lat: number, lon: number, ): string;

  /**
   * Converts any supported location format (etak address, Plus Code, UTM, or lat/lon) to a canonical etak address plus lat/lon, Plus Code, UTM, and a Google Maps URL.
   * @param location — etak address, Plus Code, UTM, or 'lat,lon'
   */
  decode(location: string): DecodeResult;

  /**
   * Returns up to maxResults candidate locations for a possibly garbled 4-word address. Tolerates wrong word order, phonetically similar words, and edit-distance errors.
   * @param address — possibly garbled 4-word address
   * @param hintLat (optional) — optional latitude hint to narrow results
   * @param hintLon (optional) — optional longitude hint to narrow results
   * @param maxResults (optional) — maximum results to return (default 5)
   */
  fuzzySearch(address: string, hintLat?: number, hintLon?: number, maxResults?: number): FuzzyResult[];

  /**
   * Returns the etak address reached by travelling a given distance in a given bearing from the source address.
   * @param address — starting etak address
   * @param bearing — compass bearing in degrees (0 = north, 90 = east)
   * @param distance — distance to travel
   * @param unit (optional) — distance unit: m (default), km, ft, yd, mi, nm
   */
  step(address: string, bearing: number, distance: number, unit?: string): string;

  /**
   * Returns the great-circle distance between two etak addresses.
   * @param address1 — first etak address
   * @param address2 — second etak address
   * @param unit (optional) — distance unit: m (default), km, ft, yd, mi, nm
   */
  distance(address1: string, address2: string, unit?: string): number;

  /**
   * Returns the compass bearing in degrees (0 = north) from address1 to address2.
   * @param address1 — source etak address
   * @param address2 — destination etak address
   */
  bearing(address1: string, address2: string): number;

  /**
   * Returns the 8 adjacent grid cells (N, NE, E, SE, S, SW, W, NW) for the given address.
   * @param address — etak address
   */
  neighbors(address: string): Neighbors;

  /**
   * Returns n evenly-spaced etak addresses along the great-circle path between address1 and address2, inclusive of both endpoints.
   * @param address1 — start etak address
   * @param address2 — end etak address
   * @param n — number of points including endpoints
   */
  interpolate(address1: string, address2: string, n: number): string[];

  /**
   * Returns the approximate ground dimensions in metres of the grid cell for the given address.
   * @param address — etak address
   */
  cellSize(address: string): CellSize;

  /**
   * Converts an etak address to a Plus Code (Open Location Code).
   * @param address — etak address
   */
  addressToPlusCode(address: string): string;

  /**
   * Converts a Plus Code (Open Location Code) to an etak address.
   * @param plusCode — Plus Code e.g. '87G7PX7V+4J'
   */
  plusCodeToAddress(plusCode: string): string;

  /**
   * Converts an etak address to a UTM coordinate.
   * @param address — etak address
   */
  addressToUTM(address: string): UTMCoord;

  /**
   * Converts a UTM coordinate to an etak address.
   * @param zone — UTM zone number
   * @param hemisphere — 'N' or 'S'
   * @param easting — easting in metres
   * @param northing — northing in metres
   */
  utmToAddress(zone: number, hemisphere: string, easting: number, northing: number): string;

}
