// @declaration: true
// @target: esnext

// Custom names are symbol keys with a prefix. Printed types and declaration files show the
// keys as the file's dialect writes them, so that the declarations read back as the same keys.

// @filename: globales.ts
//# sourceDialect=js-spa
var parseInt = (texto: string) => texto;
declare var Promise: { propia: cierto };
const usos = [parseInt("1"), Promise.propia, materializaEnt("2")];

// `valor` is the protocol name `value`, and `aCadena` is `toString`; `value` and `toString`
// are custom keys, and `nombre` is as written.
const claves = { value: 1, valor: "dos", aCadena() { devuelve "tres"; }, toString: 4, nombre: 5 };
const paso: { hecho: boolean; valor: number } = { hecho: falso, valor: 1 };
const copia = { ...paso };

// @filename: ingles.ts
// js-eng reads the canonical keys by their names.
const fromSpanish = claves.value;
const done = paso.done;
