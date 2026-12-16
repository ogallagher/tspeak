currentDirectory::/home/src/workspaces/project
useCaseSensitiveFileNames::true
Input::
//// [/home/src/workspaces/project/first.ts] *new* 
export const a = 1;
//// [/home/src/workspaces/project/tsconfig.json] *new* 
{ "compilerOptions": { "sourceDialect": "ts-unknown" } }

tsc -p .
ExitStatus:: DiagnosticsPresent_OutputsGenerated
Output::
[96mtsconfig.json[0m:[93m1[0m:[93m41[0m - [91merror[0m[90m TS6046: [0mArgument for '--sourceDialect' option must be: 'js-eng', 'js-spa', 'ts-eng', 'ts-spa'.

[7m1[0m { "compilerOptions": { "sourceDialect": "ts-unknown" } }
[7m [0m [91m                                        ~~~~~~~~~~~~[0m


Found 1 error in tsconfig.json[90m:1[0m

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
//// [/home/src/workspaces/project/first.js] *new* 
export const a = 1;


