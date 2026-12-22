// @target: esnext
// @lib: esnext
// @strict: true

// A canonical name that js-spa spells differently is a custom name where the receiver has the builtin
// property, so it is missing there. Errors suggest the dialect's spelling.

// @filename: errores.ts
//# sourceDialect=js-spa
exporta {};

const arr: number[] = [1, 2, 3];
arr.length;
arr.push(4);
arr['length'];
const { length } = arr;
Arreglo.from([1]);
nuevo Error("x").message;

// Misspelled names are compared with the dialect's spellings.
arr.pegar(4);
"abc".aMayusculas();

// Plain data has no builtin `longitud`.
const datos = { nombre: "Ana" };
datos.longitud;

// A word that is builtin on only some members of a union is an error until narrowed.
declare const unión: number[] | { longitud: string };
unión.longitud;

// Namespaces of the standard library.
const formato: Intl.DateTimeFormat = nuevo Intl.FormatoFechaHora("es");
