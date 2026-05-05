// GENERATED FILE — do not edit by hand.
// Re-generate with: task generate:bindings
// Generated: 2026-04-22
//
// Typed Dart wrapper for the etak WASM module.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';
import 'package:flutter/services.dart' show rootBundle;

// ---------------------------------------------------------------------------
// Result types
// ---------------------------------------------------------------------------

class DecodeResult {
  final String address;
  final double lat;
  final double lon;
  final String plusCode;
  final UTMCoord utm;
  final String mapsURL;

  const DecodeResult({
    required this.address,
    required this.lat,
    required this.lon,
    required this.plusCode,
    required this.utm,
    required this.mapsURL,
  });

  factory DecodeResult.fromJson(Map<String, dynamic> j) => DecodeResult(
        address:  j['address']  as String,
        lat:      (j['lat']     as num).toDouble(),
        lon:      (j['lon']     as num).toDouble(),
        plusCode: j['plusCode'] as String,
        utm:      UTMCoord.fromJson(j['utm'] as Map<String, dynamic>),
        mapsURL:  j['mapsURL']  as String,
      );
}

class FuzzyResult {
  final String address;
  final double lat;
  final double lon;
  final double score;

  const FuzzyResult({
    required this.address,
    required this.lat,
    required this.lon,
    required this.score,
  });

  factory FuzzyResult.fromJson(Map<String, dynamic> j) => FuzzyResult(
        address: j['address'] as String,
        lat:     (j['lat']   as num).toDouble(),
        lon:     (j['lon']   as num).toDouble(),
        score:   (j['score'] as num).toDouble(),
      );
}

class Neighbors {
  final String n;
  final String ne;
  final String e;
  final String se;
  final String s;
  final String sw;
  final String w;
  final String nw;

  const Neighbors({
    required this.n,  required this.ne,
    required this.e,  required this.se,
    required this.s,  required this.sw,
    required this.w,  required this.nw,
  });

  factory Neighbors.fromJson(Map<String, dynamic> j) => Neighbors(
        n:  j['n']  as String,
        ne: j['ne'] as String,
        e:  j['e']  as String,
        se: j['se'] as String,
        s:  j['s']  as String,
        sw: j['sw'] as String,
        w:  j['w']  as String,
        nw: j['nw'] as String,
      );
}

class CellSize {
  final double widthM;
  final double heightM;

  const CellSize({required this.widthM, required this.heightM});

  factory CellSize.fromJson(Map<String, dynamic> j) => CellSize(
        widthM:  (j['widthM']  as num).toDouble(),
        heightM: (j['heightM'] as num).toDouble(),
      );
}

class UTMCoord {
  final int zone;
  final String hemisphere;
  final double easting;
  final double northing;

  const UTMCoord({
    required this.zone,
    required this.hemisphere,
    required this.easting,
    required this.northing,
  });

  factory UTMCoord.fromJson(Map<String, dynamic> j) => UTMCoord(
        zone:       j['zone']       as int,
        hemisphere: j['hemisphere'] as String,
        easting:    (j['easting']   as num).toDouble(),
        northing:   (j['northing']  as num).toDouble(),
      );

  Map<String, dynamic> toJson() => {
        'zone':       zone,
        'hemisphere': hemisphere,
        'easting':    easting,
        'northing':   northing,
      };
}

// ---------------------------------------------------------------------------
// EtakException
// ---------------------------------------------------------------------------

class EtakException implements Exception {
  final String message;
  const EtakException(this.message);

  @override
  String toString() => 'EtakException: $message';
}

// ---------------------------------------------------------------------------
// EtakWasm — low-level WASM host
// ---------------------------------------------------------------------------

class EtakWasm {
  late final _Exports _exp;

  EtakWasm._();

  static Future<EtakWasm> load({
    String wasmAsset      = 'assets/etak/etak.wasm',
    String wasmExecAsset  = 'assets/etak/wasm_exec.js',
  }) async {
    final shimSrc = await rootBundle.loadString(wasmExecAsset);
    _evalJS(shimSrc);
    final wasmBytes = await rootBundle.load(wasmAsset);
    final self = EtakWasm._();
    self._exp = await _instantiate(wasmBytes.buffer.asUint8List());
    return self;
  }

  (int, int) _writeJSON(String json) {
    final bytes = utf8.encode(json);
    final ptr   = _exp.allocate(bytes.length);
    _exp.memoryView().setRange(ptr, ptr + bytes.length, bytes);
    return (ptr, bytes.length);
  }

  String _readString(int ptr, int length) {
    final bytes = _exp.memoryView().sublist(ptr, ptr + length);
    return utf8.decode(bytes);
  }

  T _callJSON<T>(
    String exportName,
    Map<String, dynamic> input,
    T Function(dynamic) fromJson,
  ) {
    final (inPtr, inLen) = _writeJSON(jsonEncode(input));
    final (outPtr, outLen) = _exp.callJsonFn(exportName, inPtr, inLen);
    _exp.deallocate(inPtr);
    final raw    = _readString(outPtr, outLen);
    _exp.deallocate(outPtr);
    final env    = jsonDecode(raw) as Map<String, dynamic>;
    final errMsg = env['error'] as String?;
    if (errMsg != null && errMsg.isNotEmpty) throw EtakException(errMsg);
    return fromJson(env['result']);
  }

  String _callEncode(double lat, double lon) {
    final (outPtr, outLen) = _exp.encode(lat, lon);
    final raw    = _readString(outPtr, outLen);
    _exp.deallocate(outPtr);
    final env    = jsonDecode(raw) as Map<String, dynamic>;
    final errMsg = env['error'] as String?;
    if (errMsg != null && errMsg.isNotEmpty) throw EtakException(errMsg);
    return env['result'] as String;
  }
}

// ---------------------------------------------------------------------------
// Etak — public API facade
// ---------------------------------------------------------------------------

class Etak {
  final EtakWasm _wasm;
  Etak._(this._wasm);

  static Future<Etak> load({
    String wasmAsset     = 'assets/etak/etak.wasm',
    String wasmExecAsset = 'assets/etak/wasm_exec.js',
  }) async {
    final wasm = await EtakWasm.load(
      wasmAsset:     wasmAsset,
      wasmExecAsset: wasmExecAsset,
    );
    return Etak._(wasm);
  }

  /// Converts a latitude and longitude to a 4-word etak address.
  String encode(double lat, double lon, ) {
    return _wasm._callEncode(lat, lon, );
  }

  /// Converts any supported location format (etak address, Plus Code, UTM, or lat/lon) to a canonical etak address plus lat/lon, Plus Code, UTM, and a Google Maps URL.
  DecodeResult decode({required String location}) {
    return _wasm._callJSON<DecodeResult>(
      'decode',
      {
      'location': location,
      },
      (d) => DecodeResult.fromJson(d as Map<String, dynamic>),
    );
  }

  /// Returns up to maxResults candidate locations for a possibly garbled 4-word address. Tolerates wrong word order, phonetically similar words, and edit-distance errors.
  List<FuzzyResult> fuzzySearch({required String address, double? hintLat, double? hintLon, int? maxResults}) {
    return _wasm._callJSON<List<FuzzyResult>>(
      'fuzzySearch',
      {
      'address': address,
      if (hintLat != null) 'hintLat': hintLat,
      if (hintLon != null) 'hintLon': hintLon,
      if (maxResults != null) 'maxResults': maxResults,
      },
      (d) => (d as List).map((e) => FuzzyResult.fromJson(e as Map<String, dynamic>)).toList(),
    );
  }

  /// Returns the etak address reached by travelling a given distance in a given bearing from the source address.
  String step({required String address, required double bearing, required double distance, String? unit}) {
    return _wasm._callJSON<String>(
      'step',
      {
      'address': address,
      'bearing': bearing,
      'distance': distance,
      if (unit != null) 'unit': unit,
      },
      (d) => d as String,
    );
  }

  /// Returns the great-circle distance between two etak addresses.
  double distance({required String address1, required String address2, String? unit}) {
    return _wasm._callJSON<double>(
      'distance',
      {
      'address1': address1,
      'address2': address2,
      if (unit != null) 'unit': unit,
      },
      (d) => (d as num).toDouble(),
    );
  }

  /// Returns the compass bearing in degrees (0 = north) from address1 to address2.
  double bearing({required String address1, required String address2}) {
    return _wasm._callJSON<double>(
      'bearing',
      {
      'address1': address1,
      'address2': address2,
      },
      (d) => (d as num).toDouble(),
    );
  }

  /// Returns the 8 adjacent grid cells (N, NE, E, SE, S, SW, W, NW) for the given address.
  Neighbors neighbors({required String address}) {
    return _wasm._callJSON<Neighbors>(
      'neighbors',
      {
      'address': address,
      },
      (d) => Neighbors.fromJson(d as Map<String, dynamic>),
    );
  }

  /// Returns n evenly-spaced etak addresses along the great-circle path between address1 and address2, inclusive of both endpoints.
  List<String> interpolate({required String address1, required String address2, required int n}) {
    return _wasm._callJSON<List<String>>(
      'interpolate',
      {
      'address1': address1,
      'address2': address2,
      'n': n,
      },
      (d) => (d as List).map((e) => String.fromJson(e as Map<String, dynamic>)).toList(),
    );
  }

  /// Returns the approximate ground dimensions in metres of the grid cell for the given address.
  CellSize cellSize({required String address}) {
    return _wasm._callJSON<CellSize>(
      'cellSize',
      {
      'address': address,
      },
      (d) => CellSize.fromJson(d as Map<String, dynamic>),
    );
  }

  /// Converts an etak address to a Plus Code (Open Location Code).
  String addressToPlusCode({required String address}) {
    return _wasm._callJSON<String>(
      'addressToPlusCode',
      {
      'address': address,
      },
      (d) => d as String,
    );
  }

  /// Converts a Plus Code (Open Location Code) to an etak address.
  String plusCodeToAddress({required String plusCode}) {
    return _wasm._callJSON<String>(
      'plusCodeToAddress',
      {
      'plusCode': plusCode,
      },
      (d) => d as String,
    );
  }

  /// Converts an etak address to a UTM coordinate.
  UTMCoord addressToUTM({required String address}) {
    return _wasm._callJSON<UTMCoord>(
      'addressToUTM',
      {
      'address': address,
      },
      (d) => UTMCoord.fromJson(d as Map<String, dynamic>),
    );
  }

  /// Converts a UTM coordinate to an etak address.
  String utmToAddress({required int zone, required String hemisphere, required double easting, required double northing}) {
    return _wasm._callJSON<String>(
      'utmToAddress',
      {
      'zone': zone,
      'hemisphere': hemisphere,
      'easting': easting,
      'northing': northing,
      },
      (d) => d as String,
    );
  }

}

// ---------------------------------------------------------------------------
// Platform stubs
// ---------------------------------------------------------------------------

void _evalJS(String src) {
  throw UnimplementedError('_evalJS must be provided by a platform shim');
}

class _Exports {
  (int, int) Function(int, int) callJsonFn(String name) => throw UnimplementedError();
  int Function(int) get allocate    => throw UnimplementedError();
  void Function(int) get deallocate => throw UnimplementedError();
  (int, int) Function(double, double) get encode => throw UnimplementedError();
  Uint8List Function() get memoryView => throw UnimplementedError();
}

Future<_Exports> _instantiate(Uint8List bytes) =>
    throw UnimplementedError('_instantiate must be provided by a platform shim');
