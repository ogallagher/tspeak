// @allowJs: true
// @checkJs: true
// @strict: true
// @target: esnext
// @lib: es5
// @noEmit: true

// @filename: spa.ts
//# sourceDialect=ts-spa
// The English name of a builtin is not bound.
parseInt("1");
undefined;
nuevo Array<number>();
sea lista: Array<number>;
clase Derivada extiende Array<number> {}

// Suggestions use the dialect's spelling.
materializaEn("1");
sea arreglo: Arreglos<number>;
nuevo Fech();

// So do the checks for names that need another library.
sea promesa: Promesa<number>;
nuevo Promesa(() => {});
nuevo Mapa();
consola;
// These are custom names, which no library has.
nuevo Map();
console;

// Names that are not core identifiers are the same in every dialect.
process;
Recor;
exporta {};

// @filename: spa.js
//# sourceDialect=js-spa
/** @type {Array<number>} */
exporta const lista = parseFloat("1");

// @filename: eng.ts
materializaEnt("1");
let lista: Arreglo<number>;
parseIn("1");
export {};

// @filename: conflicto.ts
//# sourceDialect=ts-spa
var esteGlobal = 1;
var indefinido = 1;
// This is a custom global.
var globalThis = 1;
