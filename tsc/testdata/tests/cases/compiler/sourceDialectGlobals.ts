// @allowJs: true
// @checkJs: true
// @strict: true
// @target: esnext
// @lib: esnext,dom
// @noEmit: true

// Builtin globals have a spelling in each dialect. They are the same symbols in every file.

// @filename: spa.ts
//# sourceDialect=ts-spa
exporta const entero: number = materializaEnt("1");
exporta const lista: Arreglo<number> = nuevo Arreglo<number>(3);
exporta const promesa: Promesa<string> = nuevo Promesa<string>(resuelve => resuelve("a"));
exporta const mapa = nuevo Mapa<string, Fecha>();
exporta const nada = indefinido;
exporta const global: tipode esteGlobal = esteGlobal;
exporta const límites: number[] = [Infinito, NN];
exporta enum Enumeración { infinito = Infinito }
exporta const error: Error = nuevo ErrorTipo("a");

// Types that are not core identifiers are as written.
exporta const registro: Record<string, number> = {};
exporta const parcial: Partial<{ a: number }> = {};

exporta asinc función aguarda(): Promesa<number> {
    devuelve espera promesa === "a" ? 1 : 2;
}
exporta clase MiArreglo<T> extiende Arreglo<T> {}
exporta clase MiError extiende Error {}

// A call to the global symbol function makes a unique symbol.
exporta const único: unique symbol = Símbolo();

// Locals, parameters, module bindings and labels are as written.
exporta función parámetro(parseInt: string, Array: number) {
    const Promise = Array + 1;
    parseInt: por (;;) rompe parseInt;
    devuelve parseInt + Promise;
}
const Math = { uno: 1 };
exporta const uno: number = Math.uno;
const materializaFlot = "a";
exporta const local: string = materializaFlot;
interfaz Set { propio: string }
exporta const conjunto: Set = { propio: "a" };
namespace Espacio {
    exporta const Number = "a";
    exporta const número: string = Number;
}

// @filename: eng.ts
import { entero, lista, promesa, mapa, conjunto } from "./spa.js";
export const integer: typeof entero = parseInt("1");
export const list: Array<number> = lista;
export const promise: Promise<string> = promesa;
export const map: Map<string, Date> = mapa;
// js-spa spellings are ordinary names in English.
export function materializaEnt(Arreglo: string) {
    return Arreglo + "a";
}

// @filename: spa.js
//# sourceDialect=js-spa
/** @type {Arreglo<number>} */
exporta const jsLista = nuevo Arreglo(materializaEnt("3"));
/** @type {Función} */
exporta const jsFunción = () => {};
/** @type {Objeto<string, number>} */
exporta const jsObjeto = { a: 1 };
/** @type {Promesa<Mapa<string, number>>} */
exporta const jsPromesa = nuevo Promesa(resuelve => resuelve(nuevo Mapa()));

// @filename: guion.ts
//# sourceDialect=ts-spa
// Declarations in a script use the names of globals, so these are custom globals, and not the builtins.
var unescape = { propio: 1 };
función decodeURI(a: number) { devuelve a; }
decodeURI.agregada = "a";
const agregada: string = decodeURI.agregada;
clase WeakRef { propio = 1; }
interfaz Symbol { propio: number }

// Other names are the same in every dialect.
var compartido = 1;

// This adds a member to the builtin.
interfaz Arreglo<T> { agregado: T }

// @filename: umd.d.ts
//# sourceDialect=ts-spa
exporta const dato: number;
exporta como namespace encodeURI;

// @filename: usaUmd.ts
//# sourceDialect=ts-spa
const datoGlobal: number = encodeURI.dato;
const codificado: string = codificaURI("a");

// @filename: usaGuion.ts
//# sourceDialect=ts-spa
exporta const propios: number = unescape.propio + decodeURI(1) + nuevo WeakRef().propio + compartido;
exporta const símbolo: Symbol = { propio: 1 };
exporta const agregado: number = [1].agregado;

// @filename: usaGuionEng.ts
export const shared: number = compartido;
export const added: number = [1].agregado;
export const builtins: WeakMap<object, number> = new WeakMap();

// @filename: aumenta.ts
//# sourceDialect=ts-spa
exporta {};
declare global {
    interfaz Mapa<K, V> { primero: K }
    var isNaN: { propio: string };
    función usa(a: Mapa<string, number>, b: tipode isNaN): tipode esNN;
}
exporta const primero: string = nuevo Mapa<string, number>().primero;
exporta const propio: string = isNaN.propio;
exporta const usada: boolean = usa(nuevo Mapa(), isNaN)(1);

// @filename: aumentaEng.ts
export const first: string = new Map<string, number>().primero;
