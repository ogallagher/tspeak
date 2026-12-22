//// [tests/cases/compiler/sourceDialectClassMembers.ts] ////

//// [clases.ts]
//# sourceDialect=js-spa
exporta {};

clase Pila extiende Arreglo<number> {
    override pega(...elementos: number[]): number { devuelve super.pega(...elementos); }
    override despega(): number | undefined { devuelve super.despega(); }
    cima(): number | undefined { devuelve este[este.longitud - 1]; }
}
const pila = nuevo Pila();
pila.pega(1);
const cima: number | undefined = pila.cima();
const largo: number = pila.longitud;
const comoArreglo: number[] = pila;

clase MiError extiende Error {
    override nombre = "MiError";
    constructor(override mensaje: string) { super(mensaje); }
}
const error = nuevo MiError("x");
const nombre: string = error.nombre;
const deError: Error = error;

// Generic bases.
clase Lista<T> extiende Arreglo<T> {
    override incluye(x: T): boolean { devuelve super.incluye(x); }
}
const incluye: boolean = nuevo Lista<string>().incluye("a");

// Static members are resolved on the base constructor.
clase MiFecha extiende Fecha {
    estático override ahora(): number { devuelve 0; }
    estático hoy(): MiFecha { devuelve nuevo MiFecha(MiFecha.ahora()); }
}
const ahora: number = MiFecha.ahora();

// Class expressions, and bases that are not builtin.
const Conjunto2 = clase extiende Conjunto<number> {
    override agrega(x: number): este { devuelve super.agrega(x); }
};
clase Base { longitud = 1; }
clase Derivada extiende Base { override longitud = 2; }
clase Sola { longitud = 1; pega(): vacío {} }
const deSola: number = nuevo Sola().longitud;

// A member of a class without a builtin base is as written.
clase SinBase {
    mensaje = "propio";
}
const deSinBase: string = nuevo SinBase().mensaje;

//// [ingles.ts]
// js-eng reads the overrides by their canonical names.
class Stack extends Array<number> {
    override push(...items: number[]): number { return super.push(...items); }
}
new Stack().push(1);


//// [clases.js]
class Pila extends Arreglo {
    pega(...elementos) { return super.pega(...elementos); }
    despega() { return super.despega(); }
    cima() { return this[this.longitud - 1]; }
}
const pila = new Pila();
pila.pega(1);
const cima = pila.cima();
const largo = pila.longitud;
const comoArreglo = pila;
class MiError extends Error {
    mensaje;
    nombre = "MiError";
    constructor(mensaje) {
        super(mensaje);
        this.mensaje = mensaje;
    }
}
const error = new MiError("x");
const nombre = error.nombre;
const deError = error;
// Generic bases.
class Lista extends Arreglo {
    incluye(x) { return super.incluye(x); }
}
const incluye = new Lista().incluye("a");
// Static members are resolved on the base constructor.
class MiFecha extends Fecha {
    static ahora() { return 0; }
    static hoy() { return new MiFecha(MiFecha.ahora()); }
}
const ahora = MiFecha.ahora();
// Class expressions, and bases that are not builtin.
const Conjunto2 = class extends Conjunto {
    agrega(x) { return super.agrega(x); }
};
class Base {
    longitud = 1;
}
class Derivada extends Base {
    longitud = 2;
}
class Sola {
    longitud = 1;
    pega() { }
}
const deSola = new Sola().longitud;
// A member of a class without a builtin base is as written.
class SinBase {
    mensaje = "propio";
}
const deSinBase = new SinBase().mensaje;
export {};
//// [ingles.js]
"use strict";
// js-eng reads the overrides by their canonical names.
class Stack extends Array {
    push(...items) { return super.push(...items); }
}
new Stack().push(1);
