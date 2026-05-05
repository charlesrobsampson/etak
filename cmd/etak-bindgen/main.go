// etak-bindgen generates typed host-language wrappers for the etak WASM module.
//
// It parses wasm/main.go using go/ast, extracts every exported function
// (identified by an //export <n> directive), reads the structured doc
// comments to understand input/output shapes, then renders one file per
// target language using text/template.
//
// Usage (run from the etak repo root):
//
//	go run ./cmd/etak-bindgen/main.go \
//	    -src  wasm/main.go \
//	    -dart generated/etak.dart \
//	    -js   generated/etak.js \
//	    -ts   generated/etak.d.ts
//
// The tool is also invoked by `task generate:bindings`.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
	"unicode"
)

// ---------------------------------------------------------------------------
// Data model
// ---------------------------------------------------------------------------

// Param describes a single parameter that crosses the WASM boundary directly
// as a numeric primitive (not via JSON).
type Param struct {
	Name     string
	WasmType string // "f64" | "i32"
	DartType string // "double" | "int"
	JSType   string // TypeScript type: "number"
}

// Field describes one key in a JSON input or output object.
type Field struct {
	Name     string // JSON key (camelCase)
	DartType string // Dart type annotation
	TSType   string // TypeScript type annotation
	Optional bool   // true → field may be omitted / null
	Comment  string // inline doc comment
}

// Func describes one exported WASM function.
type Func struct {
	ExportName    string
	Doc           string
	DirectParams  []Param // non-empty only for encode()
	UsesJSONInput bool
	InputFields   []Field

	ResultDartType          string
	ResultTSType            string
	ResultIsArray           bool
	ResultArrayItemDartType string
	ResultArrayItemTSType   string
}

// ---------------------------------------------------------------------------
// Static function table
// ---------------------------------------------------------------------------

var functionTable = []Func{
	{
		ExportName: "encode",
		Doc:        "Converts a latitude and longitude to a 4-word etak address.",
		DirectParams: []Param{
			{Name: "lat", WasmType: "f64", DartType: "double", JSType: "number"},
			{Name: "lon", WasmType: "f64", DartType: "double", JSType: "number"},
		},
		UsesJSONInput:  false,
		ResultDartType: "String",
		ResultTSType:   "string",
	},
	{
		ExportName:    "decode",
		Doc:           "Converts any supported location format (etak address, Plus Code, UTM, or lat/lon) to a canonical etak address plus lat/lon, Plus Code, UTM, and a Google Maps URL.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "location", DartType: "String", TSType: "string", Comment: "etak address, Plus Code, UTM, or 'lat,lon'"},
		},
		ResultDartType: "DecodeResult",
		ResultTSType:   "DecodeResult",
	},
	{
		ExportName:    "fuzzySearch",
		Doc:           "Returns up to maxResults candidate locations for a possibly garbled 4-word address. Tolerates wrong word order, phonetically similar words, and edit-distance errors.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address", DartType: "String", TSType: "string", Comment: "possibly garbled 4-word address"},
			{Name: "hintLat", DartType: "double?", TSType: "number?", Optional: true, Comment: "optional latitude hint to narrow results"},
			{Name: "hintLon", DartType: "double?", TSType: "number?", Optional: true, Comment: "optional longitude hint to narrow results"},
			{Name: "maxResults", DartType: "int?", TSType: "number?", Optional: true, Comment: "maximum results to return (default 5)"},
		},
		ResultDartType:          "List<FuzzyResult>",
		ResultTSType:            "FuzzyResult[]",
		ResultIsArray:           true,
		ResultArrayItemDartType: "FuzzyResult",
		ResultArrayItemTSType:   "FuzzyResult",
	},
	{
		ExportName:    "step",
		Doc:           "Returns the etak address reached by travelling a given distance in a given bearing from the source address.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address", DartType: "String", TSType: "string", Comment: "starting etak address"},
			{Name: "bearing", DartType: "double", TSType: "number", Comment: "compass bearing in degrees (0 = north, 90 = east)"},
			{Name: "distance", DartType: "double", TSType: "number", Comment: "distance to travel"},
			{Name: "unit", DartType: "String?", TSType: "string?", Optional: true, Comment: "distance unit: m (default), km, ft, yd, mi, nm"},
		},
		ResultDartType: "String",
		ResultTSType:   "string",
	},
	{
		ExportName:    "distance",
		Doc:           "Returns the great-circle distance between two etak addresses.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address1", DartType: "String", TSType: "string", Comment: "first etak address"},
			{Name: "address2", DartType: "String", TSType: "string", Comment: "second etak address"},
			{Name: "unit", DartType: "String?", TSType: "string?", Optional: true, Comment: "distance unit: m (default), km, ft, yd, mi, nm"},
		},
		ResultDartType: "double",
		ResultTSType:   "number",
	},
	{
		ExportName:    "bearing",
		Doc:           "Returns the compass bearing in degrees (0 = north) from address1 to address2.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address1", DartType: "String", TSType: "string", Comment: "source etak address"},
			{Name: "address2", DartType: "String", TSType: "string", Comment: "destination etak address"},
		},
		ResultDartType: "double",
		ResultTSType:   "number",
	},
	{
		ExportName:    "neighbors",
		Doc:           "Returns the 8 adjacent grid cells (N, NE, E, SE, S, SW, W, NW) for the given address.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address", DartType: "String", TSType: "string", Comment: "etak address"},
		},
		ResultDartType: "Neighbors",
		ResultTSType:   "Neighbors",
	},
	{
		ExportName:    "interpolate",
		Doc:           "Returns n evenly-spaced etak addresses along the great-circle path between address1 and address2, inclusive of both endpoints.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address1", DartType: "String", TSType: "string", Comment: "start etak address"},
			{Name: "address2", DartType: "String", TSType: "string", Comment: "end etak address"},
			{Name: "n", DartType: "int", TSType: "number", Comment: "number of points including endpoints"},
		},
		ResultDartType:          "List<String>",
		ResultTSType:            "string[]",
		ResultIsArray:           true,
		ResultArrayItemDartType: "String",
		ResultArrayItemTSType:   "string",
	},
	{
		ExportName:    "cellSize",
		Doc:           "Returns the approximate ground dimensions in metres of the grid cell for the given address.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address", DartType: "String", TSType: "string", Comment: "etak address"},
		},
		ResultDartType: "CellSize",
		ResultTSType:   "CellSize",
	},
	{
		ExportName:    "addressToPlusCode",
		Doc:           "Converts an etak address to a Plus Code (Open Location Code).",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address", DartType: "String", TSType: "string", Comment: "etak address"},
		},
		ResultDartType: "String",
		ResultTSType:   "string",
	},
	{
		ExportName:    "plusCodeToAddress",
		Doc:           "Converts a Plus Code (Open Location Code) to an etak address.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "plusCode", DartType: "String", TSType: "string", Comment: "Plus Code e.g. '87G7PX7V+4J'"},
		},
		ResultDartType: "String",
		ResultTSType:   "string",
	},
	{
		ExportName:    "addressToUTM",
		Doc:           "Converts an etak address to a UTM coordinate.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "address", DartType: "String", TSType: "string", Comment: "etak address"},
		},
		ResultDartType: "UTMCoord",
		ResultTSType:   "UTMCoord",
	},
	{
		ExportName:    "utmToAddress",
		Doc:           "Converts a UTM coordinate to an etak address.",
		UsesJSONInput: true,
		InputFields: []Field{
			{Name: "zone", DartType: "int", TSType: "number", Comment: "UTM zone number"},
			{Name: "hemisphere", DartType: "String", TSType: "string", Comment: "'N' or 'S'"},
			{Name: "easting", DartType: "double", TSType: "number", Comment: "easting in metres"},
			{Name: "northing", DartType: "double", TSType: "number", Comment: "northing in metres"},
		},
		ResultDartType: "String",
		ResultTSType:   "string",
	},
}

// ---------------------------------------------------------------------------
// Source validation
// ---------------------------------------------------------------------------

func validateAgainstSource(srcPath string) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, srcPath, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("parse %s: %w", srcPath, err)
	}

	sourceExports := map[string]bool{}
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Doc == nil {
			continue
		}
		for _, c := range fd.Doc.List {
			text := strings.TrimSpace(c.Text)
			if strings.HasPrefix(text, "//export ") {
				name := strings.TrimSpace(strings.TrimPrefix(text, "//export "))
				if name != "allocate" && name != "deallocate" {
					sourceExports[name] = true
				}
			}
		}
	}

	tableExports := map[string]bool{}
	for _, fn := range functionTable {
		tableExports[fn.ExportName] = true
	}

	var errs []string
	for name := range sourceExports {
		if !tableExports[name] {
			errs = append(errs, fmt.Sprintf("  //export %s found in source but missing from functionTable", name))
		}
	}
	for name := range tableExports {
		if !sourceExports[name] {
			errs = append(errs, fmt.Sprintf("  functionTable entry %q not found as //export in source", name))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("bindgen table out of sync with %s:\n%s", srcPath, strings.Join(errs, "\n"))
	}
	return nil
}

// ---------------------------------------------------------------------------
// Template helpers
// ---------------------------------------------------------------------------

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func dartParamList(fields []Field) string {
	if len(fields) == 0 {
		return ""
	}
	var parts []string
	for _, f := range fields {
		req := "required "
		if f.Optional || strings.HasSuffix(f.DartType, "?") {
			req = ""
		}
		parts = append(parts, req+f.DartType+" "+f.Name)
	}
	return "({" + strings.Join(parts, ", ") + "})"
}

func dartJsonMap(fields []Field) string {
	var lines []string
	for _, f := range fields {
		if f.Optional || strings.HasSuffix(f.DartType, "?") {
			lines = append(lines, fmt.Sprintf("      if (%s != null) '%s': %s,", f.Name, f.Name, f.Name))
		} else {
			lines = append(lines, fmt.Sprintf("      '%s': %s,", f.Name, f.Name))
		}
	}
	return strings.Join(lines, "\n")
}

func tsParamList(fields []Field) string {
	var parts []string
	for _, f := range fields {
		opt := ""
		tsType := f.TSType
		if f.Optional || strings.HasSuffix(tsType, "?") {
			opt = "?"
			tsType = strings.TrimSuffix(tsType, "?")
		}
		parts = append(parts, f.Name+opt+": "+tsType)
	}
	return strings.Join(parts, ", ")
}

// jsDocParams renders JSDoc @param lines for a function's input fields.
// Kept in Go code rather than template to avoid fighting {/} escaping in
// text/template (where { and } have no special meaning but - trimming and
// pipe expressions interact poorly with inline brace literals).
func jsDocParams(fn Func) string {
	var lines []string
	for _, f := range fn.InputFields {
		tsType := strings.TrimSuffix(f.TSType, "?")
		opt := ""
		if f.Optional {
			opt = " (optional)"
		}
		lines = append(lines, fmt.Sprintf("   * @param {%s} %s%s %s", tsType, f.Name, opt, f.Comment))
	}
	for _, p := range fn.DirectParams {
		lines = append(lines, fmt.Sprintf("   * @param {%s} %s", p.JSType, p.Name))
	}
	return strings.Join(lines, "\n")
}

// tsDocParams renders JSDoc @param lines for the TypeScript declarations file.
func tsDocParams(fn Func) string {
	var lines []string
	for _, f := range fn.InputFields {
		opt := ""
		if f.Optional {
			opt = " (optional)"
		}
		lines = append(lines, fmt.Sprintf("   * @param %s%s — %s", f.Name, opt, f.Comment))
	}
	return strings.Join(lines, "\n")
}

var tmplFuncs = template.FuncMap{
	"upperFirst":    upperFirst,
	"dartParamList": dartParamList,
	"dartJsonMap":   dartJsonMap,
	"tsParamList":   tsParamList,
	"jsDocParams":   jsDocParams,
	"tsDocParams":   tsDocParams,
	"now":           func() string { return time.Now().UTC().Format("2006-01-02") },
	"join":          strings.Join,
	"hasSuffix":     strings.HasSuffix,
	"trimSuffix":    strings.TrimSuffix,
	"not":           func(b bool) bool { return !b },
}

// ---------------------------------------------------------------------------
// Templates
// ---------------------------------------------------------------------------

const dartTemplate = `// GENERATED FILE — do not edit by hand.
// Re-generate with: task generate:bindings
// Generated: {{now}}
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
{{range .}}
  /// {{.Doc}}
  {{- if not .UsesJSONInput}}
  {{.ResultDartType}} {{.ExportName}}({{range .DirectParams}}{{.DartType}} {{.Name}}, {{end}}) {
    return _wasm._callEncode({{range .DirectParams}}{{.Name}}, {{end}});
  }
  {{- else}}
  {{.ResultDartType}} {{.ExportName}}{{dartParamList .InputFields}} {
    {{- if .ResultIsArray}}
    return _wasm._callJSON<{{.ResultDartType}}>(
      '{{.ExportName}}',
      {
{{dartJsonMap .InputFields}}
      },
      (d) => (d as List).map((e) => {{.ResultArrayItemDartType}}.fromJson(e as Map<String, dynamic>)).toList(),
    );
    {{- else if eq .ResultDartType "String"}}
    return _wasm._callJSON<String>(
      '{{.ExportName}}',
      {
{{dartJsonMap .InputFields}}
      },
      (d) => d as String,
    );
    {{- else if eq .ResultDartType "double"}}
    return _wasm._callJSON<double>(
      '{{.ExportName}}',
      {
{{dartJsonMap .InputFields}}
      },
      (d) => (d as num).toDouble(),
    );
    {{- else}}
    return _wasm._callJSON<{{.ResultDartType}}>(
      '{{.ExportName}}',
      {
{{dartJsonMap .InputFields}}
      },
      (d) => {{.ResultDartType}}.fromJson(d as Map<String, dynamic>),
    );
    {{- end}}
  }
  {{- end}}
{{end}}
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
`

// jsTemplate uses jsDocParams helper (Go function) instead of inline template
// syntax for JSDoc {type} annotations, avoiding text/template parse conflicts
// with brace literals and the - whitespace-trim operator.
const jsTemplate = `// GENERATED FILE — do not edit by hand.
// Re-generate with: task generate:bindings
// Generated: {{now}}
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
{{range .}}
  /**
   * {{.Doc}}
{{jsDocParams .}}
   * @returns {{"{" }}{{.ResultTSType}}{{" }"}}
   */
  {{.ExportName}}({{if .UsesJSONInput}}{{tsParamList .InputFields}}{{else}}{{range .DirectParams}}{{.Name}}, {{end}}{{end}}) {
    {{- if not .UsesJSONInput}}
    return this.#wasm.#callEncode({{range .DirectParams}}{{.Name}}, {{end}});
    {{- else}}
    return this.#wasm.#callJSON('{{.ExportName}}', { {{range .InputFields}}{{.Name}}, {{end}} });
    {{- end}}
  }
{{end}}
}
`

const tsTemplate = `// GENERATED FILE — do not edit by hand.
// Re-generate with: task generate:bindings
// Generated: {{now}}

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
{{range .}}
  /**
   * {{.Doc}}
{{tsDocParams .}}
   */
  {{.ExportName}}({{if .UsesJSONInput}}{{tsParamList .InputFields}}{{else}}{{range .DirectParams}}{{.Name}}: {{.JSType}}, {{end}}{{end}}): {{.ResultTSType}};
{{end}}
}
`

// ---------------------------------------------------------------------------
// Rendering and main
// ---------------------------------------------------------------------------

func render(tmplSrc string, data []Func) ([]byte, error) {
	t, err := template.New("").Funcs(tmplFuncs).Parse(tmplSrc)
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("execute template: %w", err)
	}
	return buf.Bytes(), nil
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func main() {
	src := flag.String("src", "wasm/main.go", "path to wasm/main.go")
	dartOut := flag.String("dart", "generated/etak.dart", "output path for Dart wrapper")
	jsOut := flag.String("js", "generated/etak.js", "output path for JS module")
	tsOut := flag.String("ts", "generated/etak.d.ts", "output path for TS declarations")
	flag.Parse()

	if err := validateAgainstSource(*src); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ function table matches", *src)

	for _, target := range []struct {
		tmpl string
		out  string
		name string
	}{
		{dartTemplate, *dartOut, "dart"},
		{jsTemplate, *jsOut, "js"},
		{tsTemplate, *tsOut, "ts"},
	} {
		src, err := render(target.tmpl, functionTable)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s render: %v\n", target.name, err)
			os.Exit(1)
		}
		if err := writeFile(target.out, src); err != nil {
			fmt.Fprintf(os.Stderr, "%s write: %v\n", target.name, err)
			os.Exit(1)
		}
		fmt.Println("✓ wrote", target.out)
	}
}
