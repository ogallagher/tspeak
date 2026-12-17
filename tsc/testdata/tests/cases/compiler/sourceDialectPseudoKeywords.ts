// @allowJs: true
// @checkJs: true
// @strict: true
// @target: esnext
// @module: esnext
// @noEmit: true

// @filename: otro.ts
export const otro = 1;
export const dos = 2;
export default 3;

// @filename: pseudo.ts
//# sourceDialect=ts-spa
importa tres, { otro como uno, dos } desde "./otro";
importa * como espacio desde "./otro";
importa type { otro como tipo } desde "./otro";
exporta { uno como primero, dos };
exporta { otro como otraVez } desde "./otro";
exporta * desde "./otro";
exporta * como todo desde "./otro";

const suma: number = uno + dos + tres + espacio.otro;
type Uno = tipode tipo;
const url = importa.meta;

función Objetivo() {
    devuelve nuevo.dest === indefinido;
}
por (const x de [1, 2]) { x.toFixed(); }
asinc función recorre(xs: AsyncIterable<number>) {
    por espera (const x de xs) { x.toFixed(); }
}

// Outside their grammar positions, they are identifiers and property names.
const como = 1, desde = 2, de = 3, dest = 4, meta = 5, afirma = 6;
const caja = { como, desde, de, dest, meta, afirma, constructor: 7, argumentos: 8 };
const total: number = caja.como + caja.desde + caja.de + caja.dest + caja.meta + caja.afirma + caja.argumentos;

// The English spellings are ordinary names.
const as = 1, from = 2, of = 3, target = 4, assert = 5;
const box = { as, from, of, target, assert };

clase Base {
    "constructor"(público valor: number) {}
}
nuevo Base(1).valor.toFixed();

// @filename: pseudo.js
//# sourceDialect=js-spa
importa { otro como uno } desde "./otro";
exporta { uno como unoJs };
función ObjetivoJs() {
    devuelve nuevo.dest;
}
const metaJs = importa.meta;
