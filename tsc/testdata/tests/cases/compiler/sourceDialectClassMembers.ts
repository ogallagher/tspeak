// @target: esnext
// @lib: esnext
// @strict: true
// @noImplicitOverride: true

// Class members are resolved when the class is defined, on its parent: a member spelled like a builtin
// property of the base class overrides it, and static members are resolved on the base constructor.

// @filename: clases.ts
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

// @filename: ingles.ts
// js-eng reads the overrides by their canonical names.
class Stack extends Array<number> {
    override push(...items: number[]): number { return super.push(...items); }
}
new Stack().push(1);
