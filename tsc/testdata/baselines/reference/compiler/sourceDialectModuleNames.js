//// [tests/cases/compiler/sourceDialectModuleNames.ts] ////

//// [english.ts]
export const value = 1;
export const length = 2;
export const longitud = 3;
export default function english() { return "default"; }

//// [datos.json]
{ "value": 1, "valor": 2 }

//// [espanol.ts]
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

//// [errores.ts]
//# sourceDialect=js-spa
// `value` and `default` are custom names in js-spa.
importa { value } desde "./english";
importa { default como d } desde "./english";
importa * como espacio desde "./english";
espacio.value;
espacio.default;

//// [back.ts]
import espanol, { next, done, nombre, reexportado } from "./espanol";
import * as ns from "./espanol";
const fromSpanish = [espanol(), next, done, nombre, reexportado, ns.default(), ns.next];


//// [english.js]
export const value = 1;
export const length = 2;
export const longitud = 3;
export default function english() { return "default"; }
//// [espanol.js]
//# sourceDialect=js-spa
import { valor, length, longitud } from "./english";
import porDefecto, { defecto as tambienPorDefecto } from "./english";
import * as espacio from "./english";
import datos from "./datos.json";
const usos = [valor, length, longitud, porDefecto(), tambienPorDefecto()];
const desdeEspacio = [espacio.valor, espacio.length, espacio.defecto()];
const deJSON = datos.valor;
export const siguiente = 1;
export const nombre = "como se escribe";
const hechoLocal = true;
export { hechoLocal as hecho };
export default function espanol() { return "defecto"; }
export { valor as reexportado } from "./english";
//// [errores.js]
import * as espacio from "./english";
espacio.value;
espacio.default;
//// [back.js]
import espanol, { next, done, nombre, reexportado } from "./espanol";
import * as ns from "./espanol";
const fromSpanish = [espanol(), next, done, nombre, reexportado, ns.default(), ns.next];
