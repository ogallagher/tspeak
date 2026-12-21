//// [tests/cases/compiler/sourceDialectProtocols.ts] ////

//// [tipos.ts]
export interface Step { done: boolean; value: number }
export interface Serializable { toJSON(): string }
export interface Printable { toString(): string; name: string }

//// [protocolos.ts]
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

//// [ingles.ts]
// js-eng reads the same keys by their canonical names.
import { literal } from "./protocolos";
const done: boolean = literal.done;
const value: number = literal.value;


//// [tipos.js]
export {};
//// [protocolos.js]
// Object literal keys.
const paso = { hecho: true, valor: 2 };
const serializable = { aJSON() { return "x"; } };
const imprimible = { aCadena() { return "x"; }, name: "como se escribe" };
const conComillas = { 'hecho': false, ['valor']: 3 };
const propio = { value: 1, nombre: "a" };
const leido = propio.value;
// Member access, constant string keys and `in`.
const hecho = paso.hecho;
const valor = paso['valor'];
const tieneValor = 'valor' in paso;
// Destructuring.
const { valor: v, hecho: h } = paso;
const { valor: otroValor } = { valor: 1 };
// Thenables.
const luegoPropio = { luego(resuelve) { resuelve(1); } };
async function esperaLuego() {
    return await luegoPropio;
}
// Descriptors.
const descriptor = { valor: 1, escribible: true, configurable: false };
const escribible = descriptor.escribible;
// Classes, parameter properties and interfaces.
class Paso {
    valor;
    hecho = false;
    constructor(valor) {
        this.valor = valor;
    }
}
const desdeClase = new Paso(1).valor;
const iterado = { hecho: true, siguiente() { return iterado; } };
// Enums and namespaces are objects, whose keys follow the same rules.
var Orden;
(function (Orden) {
    Orden[Orden["valor"] = 1] = "valor";
    Orden[Orden["despues"] = 2] = "despues";
})(Orden || (Orden = {}));
const orden = Orden.valor;
var Espacio;
(function (Espacio) {
    Espacio.valor = 1;
    Espacio.doble = Espacio.valor * 2;
})(Espacio || (Espacio = {}));
const deEspacio = Espacio.valor;
// Properties assigned to a function.
function ayuda() { }
ayuda.valor = 1;
const deFuncion = ayuda.valor;
export const literal = { hecho: true, valor: 2, value: "propio" };
//// [ingles.js]
// js-eng reads the same keys by their canonical names.
import { literal } from "./protocolos";
const done = literal.done;
const value = literal.value;
