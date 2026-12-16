currentDirectory::/home/src/workspaces/solution
useCaseSensitiveFileNames::true
Input::
//// [/home/src/workspaces/solution/app/index.ts] *new* 
importa { eng } desde "../eng";
importa { spa } desde "../spa";
exporta const results = [eng(), spa()];
//// [/home/src/workspaces/solution/app/tsconfig.json] *new* 
{
    "compilerOptions": { "composite": true, "sourceDialect": "js-spa" },
    "references": [{ "path": "../eng" }, { "path": "../spa" }]
}
//// [/home/src/workspaces/solution/eng/index.ts] *new* 
export function eng(): void {}
//// [/home/src/workspaces/solution/eng/tsconfig.json] *new* 
{
    "compilerOptions": { "composite": true }
}
//// [/home/src/workspaces/solution/spa/index.ts] *new* 
exporta función spa(): vacío {}
//// [/home/src/workspaces/solution/spa/tsconfig.json] *new* 
{
    "compilerOptions": { "composite": true, "sourceDialect": "js-spa" }
}

tsc --build app --verbose
ExitStatus:: Success
Output::
[[90mHH:MM:SS AM[0m] Projects in this build: 
    * eng/tsconfig.json
    * spa/tsconfig.json
    * app/tsconfig.json

[[90mHH:MM:SS AM[0m] Project 'eng/tsconfig.json' is out of date because output file 'eng/tsconfig.tsbuildinfo' does not exist

[[90mHH:MM:SS AM[0m] Building project 'eng/tsconfig.json'...

[[90mHH:MM:SS AM[0m] Project 'spa/tsconfig.json' is out of date because output file 'spa/tsconfig.tsbuildinfo' does not exist

[[90mHH:MM:SS AM[0m] Building project 'spa/tsconfig.json'...

[[90mHH:MM:SS AM[0m] Project 'app/tsconfig.json' is out of date because output file 'app/tsconfig.tsbuildinfo' does not exist

[[90mHH:MM:SS AM[0m] Building project 'app/tsconfig.json'...

//// [/home/src/tslibs/TS/Lib/lib.es2026.full.d.ts] *Lib*
/// <reference no-default-lib="true"/>
interface Boolean {}
interface Function {}
interface CallableFunction {}
interface NewableFunction {}
interface IArguments {}
interface Number { toExponential: any; }
interface Object {}
interface RegExp {}
interface String { charAt: any; }
interface Array<T> { length: number; [n: number]: T; }
interface ReadonlyArray<T> {}
interface SymbolConstructor {
    (desc?: string | number): symbol;
    for(name: string): symbol;
    readonly toStringTag: symbol;
}
declare var Symbol: SymbolConstructor;
interface Symbol {
    readonly [Symbol.toStringTag]: string;
}
declare const console: { log(msg: any): void; };
//// [/home/src/workspaces/solution/app/index.d.ts] *new* 
export declare const results: void[];

//// [/home/src/workspaces/solution/app/index.js] *new* 
import { eng } from "../eng";
import { spa } from "../spa";
export const results = [eng(), spa()];

//// [/home/src/workspaces/solution/app/tsconfig.tsbuildinfo] *new* 
{"version":"FakeTSVersion","root":[4],"fileNames":["lib.es2026.full.d.ts","../eng/index.d.ts","../spa/index.d.ts","./index.ts"],"fileInfos":[{"version":"8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };","affectsGlobalScope":true,"impliedNodeFormat":1},"1b3b30f7ca9f885a12a6ea0ffa2acec8-export declare function eng(): void;\n","3b22cab61642d8edcc903447f290d42d-export declare function spa(): void;\n",{"version":"59897716651b1ec56e3ec8b85b9460a9-importa { eng } desde \"../eng\";\nimporta { spa } desde \"../spa\";\nexporta const results = [eng(), spa()];","signature":"8f54055021fe962ab655efe58c15826e-export declare const results: void[];\n","impliedNodeFormat":1}],"fileIdsList":[[2,3]],"options":{"composite":true,"sourceDialect":2},"referencedMap":[[4,1]],"latestChangedDtsFile":"./index.d.ts"}
//// [/home/src/workspaces/solution/app/tsconfig.tsbuildinfo.readable.baseline.txt] *new* 
{
  "version": "FakeTSVersion",
  "root": [
    {
      "files": [
        "./index.ts"
      ],
      "original": 4
    }
  ],
  "fileNames": [
    "lib.es2026.full.d.ts",
    "../eng/index.d.ts",
    "../spa/index.d.ts",
    "./index.ts"
  ],
  "fileInfos": [
    {
      "fileName": "lib.es2026.full.d.ts",
      "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "signature": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "affectsGlobalScope": true,
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
        "affectsGlobalScope": true,
        "impliedNodeFormat": 1
      }
    },
    {
      "fileName": "../eng/index.d.ts",
      "version": "1b3b30f7ca9f885a12a6ea0ffa2acec8-export declare function eng(): void;\n",
      "signature": "1b3b30f7ca9f885a12a6ea0ffa2acec8-export declare function eng(): void;\n",
      "impliedNodeFormat": "CommonJS"
    },
    {
      "fileName": "../spa/index.d.ts",
      "version": "3b22cab61642d8edcc903447f290d42d-export declare function spa(): void;\n",
      "signature": "3b22cab61642d8edcc903447f290d42d-export declare function spa(): void;\n",
      "impliedNodeFormat": "CommonJS"
    },
    {
      "fileName": "./index.ts",
      "version": "59897716651b1ec56e3ec8b85b9460a9-importa { eng } desde \"../eng\";\nimporta { spa } desde \"../spa\";\nexporta const results = [eng(), spa()];",
      "signature": "8f54055021fe962ab655efe58c15826e-export declare const results: void[];\n",
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "59897716651b1ec56e3ec8b85b9460a9-importa { eng } desde \"../eng\";\nimporta { spa } desde \"../spa\";\nexporta const results = [eng(), spa()];",
        "signature": "8f54055021fe962ab655efe58c15826e-export declare const results: void[];\n",
        "impliedNodeFormat": 1
      }
    }
  ],
  "fileIdsList": [
    [
      "../eng/index.d.ts",
      "../spa/index.d.ts"
    ]
  ],
  "options": {
    "composite": true,
    "sourceDialect": 2
  },
  "referencedMap": {
    "./index.ts": [
      "../eng/index.d.ts",
      "../spa/index.d.ts"
    ]
  },
  "latestChangedDtsFile": "./index.d.ts",
  "size": 1457
}
//// [/home/src/workspaces/solution/eng/index.d.ts] *new* 
export declare function eng(): void;

//// [/home/src/workspaces/solution/eng/index.js] *new* 
export function eng() { }

//// [/home/src/workspaces/solution/eng/tsconfig.tsbuildinfo] *new* 
{"version":"FakeTSVersion","root":[2],"fileNames":["lib.es2026.full.d.ts","./index.ts"],"fileInfos":[{"version":"8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };","affectsGlobalScope":true,"impliedNodeFormat":1},{"version":"974049ae682fbaf39ebf8b3c40cdf240-export function eng(): void {}","signature":"1b3b30f7ca9f885a12a6ea0ffa2acec8-export declare function eng(): void;\n","impliedNodeFormat":1}],"options":{"composite":true},"latestChangedDtsFile":"./index.d.ts"}
//// [/home/src/workspaces/solution/eng/tsconfig.tsbuildinfo.readable.baseline.txt] *new* 
{
  "version": "FakeTSVersion",
  "root": [
    {
      "files": [
        "./index.ts"
      ],
      "original": 2
    }
  ],
  "fileNames": [
    "lib.es2026.full.d.ts",
    "./index.ts"
  ],
  "fileInfos": [
    {
      "fileName": "lib.es2026.full.d.ts",
      "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "signature": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "affectsGlobalScope": true,
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
        "affectsGlobalScope": true,
        "impliedNodeFormat": 1
      }
    },
    {
      "fileName": "./index.ts",
      "version": "974049ae682fbaf39ebf8b3c40cdf240-export function eng(): void {}",
      "signature": "1b3b30f7ca9f885a12a6ea0ffa2acec8-export declare function eng(): void;\n",
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "974049ae682fbaf39ebf8b3c40cdf240-export function eng(): void {}",
        "signature": "1b3b30f7ca9f885a12a6ea0ffa2acec8-export declare function eng(): void;\n",
        "impliedNodeFormat": 1
      }
    }
  ],
  "options": {
    "composite": true
  },
  "latestChangedDtsFile": "./index.d.ts",
  "size": 1125
}
//// [/home/src/workspaces/solution/spa/index.d.ts] *new* 
export declare function spa(): void;

//// [/home/src/workspaces/solution/spa/index.js] *new* 
export function spa() { }

//// [/home/src/workspaces/solution/spa/tsconfig.tsbuildinfo] *new* 
{"version":"FakeTSVersion","root":[2],"fileNames":["lib.es2026.full.d.ts","./index.ts"],"fileInfos":[{"version":"8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };","affectsGlobalScope":true,"impliedNodeFormat":1},{"version":"6f348f8d5cbb603eece9c20c88a63ac7-exporta función spa(): vacío {}","signature":"3b22cab61642d8edcc903447f290d42d-export declare function spa(): void;\n","impliedNodeFormat":1}],"options":{"composite":true,"sourceDialect":2},"latestChangedDtsFile":"./index.d.ts"}
//// [/home/src/workspaces/solution/spa/tsconfig.tsbuildinfo.readable.baseline.txt] *new* 
{
  "version": "FakeTSVersion",
  "root": [
    {
      "files": [
        "./index.ts"
      ],
      "original": 2
    }
  ],
  "fileNames": [
    "lib.es2026.full.d.ts",
    "./index.ts"
  ],
  "fileInfos": [
    {
      "fileName": "lib.es2026.full.d.ts",
      "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "signature": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "affectsGlobalScope": true,
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
        "affectsGlobalScope": true,
        "impliedNodeFormat": 1
      }
    },
    {
      "fileName": "./index.ts",
      "version": "6f348f8d5cbb603eece9c20c88a63ac7-exporta función spa(): vacío {}",
      "signature": "3b22cab61642d8edcc903447f290d42d-export declare function spa(): void;\n",
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "6f348f8d5cbb603eece9c20c88a63ac7-exporta función spa(): vacío {}",
        "signature": "3b22cab61642d8edcc903447f290d42d-export declare function spa(): void;\n",
        "impliedNodeFormat": 1
      }
    }
  ],
  "options": {
    "composite": true,
    "sourceDialect": 2
  },
  "latestChangedDtsFile": "./index.d.ts",
  "size": 1146
}

eng/tsconfig.json::
SemanticDiagnostics::
*refresh*    /home/src/tslibs/TS/Lib/lib.es2026.full.d.ts
*refresh*    /home/src/workspaces/solution/eng/index.ts
Signatures::
(stored at emit) /home/src/workspaces/solution/eng/index.ts

spa/tsconfig.json::
SemanticDiagnostics::
*refresh*    /home/src/tslibs/TS/Lib/lib.es2026.full.d.ts
*refresh*    /home/src/workspaces/solution/spa/index.ts
Signatures::
(stored at emit) /home/src/workspaces/solution/spa/index.ts

app/tsconfig.json::
SemanticDiagnostics::
*refresh*    /home/src/tslibs/TS/Lib/lib.es2026.full.d.ts
*refresh*    /home/src/workspaces/solution/eng/index.d.ts
*refresh*    /home/src/workspaces/solution/spa/index.d.ts
*refresh*    /home/src/workspaces/solution/app/index.ts
Signatures::
(stored at emit) /home/src/workspaces/solution/app/index.ts
