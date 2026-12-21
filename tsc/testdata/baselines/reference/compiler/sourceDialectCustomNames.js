//// [tests/cases/compiler/sourceDialectCustomNames.ts] ////

//// [globales.ts]
//# sourceDialect=js-spa
var parseInt = (texto: string) => texto;
declare var Promise: { propia: cierto };
const usos = [parseInt("1"), Promise.propia, materializaEnt("2")];

// `valor` is the protocol name `value`, and `aCadena` is `toString`; `value` and `toString`
// are custom keys, and `nombre` is as written.
const claves = { value: 1, valor: "dos", aCadena() { devuelve "tres"; }, toString: 4, nombre: 5 };
const paso: { hecho: boolean; valor: number } = { hecho: falso, valor: 1 };
const copia = { ...paso };

//// [ingles.ts]
// js-eng reads the canonical keys by their names.
const fromSpanish = claves.value;
const done = paso.done;


//// [globales.js]
"use strict";
//# sourceDialect=js-spa
var parseInt = (texto) => texto;
const usos = [parseInt("1"), Promise.propia, materializaEnt("2")];
// `valor` is the protocol name `value`, and `aCadena` is `toString`; `value` and `toString`
// are custom keys, and `nombre` is as written.
const claves = { value: 1, valor: "dos", aCadena() { return "tres"; }, toString: 4, nombre: 5 };
const paso = { hecho: false, valor: 1 };
const copia = { ...paso };
//// [ingles.js]
"use strict";
// js-eng reads the canonical keys by their names.
const fromSpanish = claves.value;
const done = paso.done;


//// [globales.d.ts]
declare var parseInt: (texto: string) => string;
declare var Promise: {
    propia: true;
};
declare const usos: (string | number | true)[];
declare const claves: {
    value: number;
    valor: string;
    aCadena(): string;
    toString: number;
    nombre: number;
};
declare const paso: {
    hecho: boolean;
    valor: number;
};
declare const copia: {
    hecho: boolean;
    valor: number;
};
//// [ingles.d.ts]
declare const fromSpanish: string;
declare const done: boolean;


//// [DtsFileErrors]


globales.d.ts(1,13): error TS2300: Duplicate identifier 'parseInt'.
globales.d.ts(2,13): error TS2403: Subsequent variable declarations must have the same type.  Variable 'Promise' must be of type 'PromiseConstructor', but here has type '{ propia: true; }'.


==== globales.d.ts (2 errors) ====
    declare var parseInt: (texto: string) => string;
                ~~~~~~~~
!!! error TS2300: Duplicate identifier 'parseInt'.
!!! related TS6203 lib.es5.d.ts:--:--: 'parseInt' was also declared here.
    declare var Promise: {
                ~~~~~~~
!!! error TS2403: Subsequent variable declarations must have the same type.  Variable 'Promise' must be of type 'PromiseConstructor', but here has type '{ propia: true; }'.
!!! related TS6203 lib.es2015.promise.d.ts:--:--: 'Promise' was also declared here.
        propia: true;
    };
    declare const usos: (string | number | true)[];
    declare const claves: {
        value: number;
        valor: string;
        aCadena(): string;
        toString: number;
        nombre: number;
    };
    declare const paso: {
        hecho: boolean;
        valor: number;
    };
    declare const copia: {
        hecho: boolean;
        valor: number;
    };
    
==== ingles.d.ts (0 errors) ====
    declare const fromSpanish: string;
    declare const done: boolean;
    