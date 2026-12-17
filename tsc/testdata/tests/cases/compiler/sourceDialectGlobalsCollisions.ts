// @strict: true
// @target: esnext
// @noEmit: true

// Reading or writing a builtin global throws when another dialect declares a global of the same spelling.

// @filename: spa.ts
//# sourceDialect=ts-spa
var parseInt = 1;
var NaN = 1;
var undefined = 1;
interfaz Date { propio: number }
// Reading its own custom global is fine.
parseInt;
materializaEnt("1");
// Declared in English.
materializaFlot("1");
nuevo Fecha();

// @filename: eng.ts
var materializaFlot = 1;
materializaFlot;
parseFloat("1");
// Declared in js-spa.
parseInt("1");
parseInt = () => 1;
typeof parseInt;
// Types do not exist at run time, so they do not collide.
type T = typeof parseInt;
let date: Date = new Date();
NaN;
// This is a constant, so it does not collide.
undefined;
function local(parseInt: string) {
    return parseInt;
}

// @filename: módulo.ts
//# sourceDialect=ts-spa
// Module bindings are not globals.
exporta const isNaN = 1;
exporta const usa = materializaFlot;

// @filename: module.ts
export const a = isNaN(1);
export const b = parseInt("1");
