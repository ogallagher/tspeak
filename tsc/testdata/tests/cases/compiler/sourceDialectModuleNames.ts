// @target: esnext
// @module: esnext
// @moduleResolution: bundler
// @resolveJsonModule: true
// @strict: true

// Module export names are as written, except `default` and language protocol names, which
// are keys of namespace objects. Local bindings are as written.

// @filename: english.ts
export const value = 1;
export const length = 2;
export const longitud = 3;
export default function english() { return "default"; }

// @filename: datos.json
{ "value": 1, "valor": 2 }

// @filename: espanol.ts
//# sourceDialect=js-spa
importa { valor, length, longitud } desde "./english";
importa porDefecto, { defecto como tambienPorDefecto } desde "./english";
importa * como espacio desde "./english";
importa datos desde "./datos.json";

const usos = [valor, length, longitud, porDefecto(), tambienPorDefecto()];
const desdeEspacio = [espacio.valor, espacio.length, espacio.defecto()];
const deJSON: number = datos.valor;

exporta const siguiente = 1;
exporta const nombre = "como se escribe";
const hechoLocal = cierto;
exporta { hechoLocal como hecho };
exporta defecto función espanol() { devuelve "defecto"; }
exporta { valor como reexportado } desde "./english";

// @filename: errores.ts
//# sourceDialect=js-spa
// `value` and `default` are custom names in js-spa.
importa { value } desde "./english";
importa { default como d } desde "./english";
importa * como espacio desde "./english";
espacio.value;
espacio.default;

// @filename: back.ts
import espanol, { next, done, nombre, reexportado } from "./espanol";
import * as ns from "./espanol";
const fromSpanish = [espanol(), next, done, nombre, reexportado, ns.default(), ns.next];
