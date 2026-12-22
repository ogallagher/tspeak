//// [tests/cases/compiler/sourceDialectClassMembersErrors.ts] ////

//// [clases.ts]
//# sourceDialect=js-spa
exporta {};

// The canonical name is a custom name on a builtin base, so it overrides nothing.
clase Pila extiende Arreglo<number> {
    override push(x: number): number { devuelve 0; }
    pega(...elementos: number[]): number { devuelve 0; }
}

// Overrides are checked by canonical names.
clase MiError extiende Error {
    override mensaje = 1;
}

// Circular bases.
clase A extiende B { longitud = 1; }
clase B extiende A { pega() {} }


//// [clases.js]
// The canonical name is a custom name on a builtin base, so it overrides nothing.
class Pila extends Arreglo {
    push(x) { return 0; }
    pega(...elementos) { return 0; }
}
// Overrides are checked by canonical names.
class MiError extends Error {
    mensaje = 1;
}
// Circular bases.
class A extends B {
    longitud = 1;
}
class B extends A {
    pega() { }
}
export {};
