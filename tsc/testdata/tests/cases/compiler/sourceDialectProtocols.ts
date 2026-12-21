// @target: esnext
// @strict: true

// Language protocol names are core in every property position, and object and class literal
// keys also convert Object.prototype names. Other names are as written, and a canonical name
// that js-spa spells differently is a custom key there.

// @filename: tipos.ts
export interface Step { done: boolean; value: number }
export interface Serializable { toJSON(): string }
export interface Printable { toString(): string; name: string }

// @filename: protocolos.ts
//# sourceDialect=js-spa
importa type { Step, Serializable, Printable } desde "./tipos";

// Object literal keys.
const paso: Step = { hecho: cierto, valor: 2 };
const serializable: Serializable = { aJSON() { devuelve "x"; } };
const imprimible: Printable = { aCadena() { devuelve "x"; }, name: "como se escribe" };
const conComillas: Step = { 'hecho': falso, ['valor']: 3 };
const propio = { value: 1, nombre: "a" };
const leido: number = propio.value;

// Member access, constant string keys and `in`.
const hecho: boolean = paso.hecho;
const valor: number = paso['valor'];
const tieneValor = 'valor' en paso;

// Destructuring.
const { valor: v, hecho: h } = paso;
const { valor: otroValor } = { valor: 1 };

// Thenables.
const luegoPropio = { luego(resuelve: (v: number) => vacío) { resuelve(1); } };
asinc función esperaLuego(): Promesa<number> {
    devuelve espera luegoPropio;
}

// Descriptors.
const descriptor: PropertyDescriptor = { valor: 1, escribible: cierto, configurable: falso };
const escribible: boolean | undefined = descriptor.escribible;

// Classes, parameter properties and interfaces.
clase Paso implementa Step {
    hecho = falso;
    constructor(público valor: number) {}
}
const desdeClase: number = nuevo Paso(1).valor;
interfaz Iterado { hecho: boolean; siguiente(): Iterado }
const iterado: Iterado = { hecho: cierto, siguiente() { devuelve iterado; } };

// Enums and namespaces are objects, whose keys follow the same rules.
enum Orden { valor = 1, despues = valor + 1 }
const orden: Orden = Orden.valor;
namespace Espacio {
    exporta const valor = 1;
    exporta const doble = valor * 2;
}
const deEspacio: number = Espacio.valor;

// Properties assigned to a function.
función ayuda() {}
ayuda.valor = 1;
const deFuncion: number = ayuda.valor;

exporta const literal = { hecho: cierto, valor: 2, value: "propio" };

// @filename: ingles.ts
// js-eng reads the same keys by their canonical names.
import { literal } from "./protocolos";
const done: boolean = literal.done;
const value: number = literal.value;
