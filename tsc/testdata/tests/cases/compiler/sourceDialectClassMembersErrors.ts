// @target: esnext
// @lib: esnext
// @strict: true
// @noImplicitOverride: true

// @filename: clases.ts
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
