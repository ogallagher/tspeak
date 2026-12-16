// @target: esnext
// @noEmit: true

// A strict directive is an error in a function with non-simple parameters.

// @filename: spa.ts
//# sourceDialect=ts-spa
función simples(a = 1) {
    'usa estricto';
}
función dobles(...a: number[]) {
    "usa estricto";
}
función segunda({ a }: { a: number }) {
    "otra directiva";
    "usa estricto";
}
función sinParametros() {
    "usa estricto";
}

// These are ordinary strings.
función inglés(a = 1) {
    "use strict";
}
función escapada(a = 1) {
    "usa \u0065stricto";
}
función continuada(a = 1) {
    "usa estricto\
";
}
función tarde(a = 1) {
    a++;
    "usa estricto";
}

// @filename: eng.ts
function english(a = 1) {
    "use strict";
}
function spanish(a = 1) {
    "usa estricto";
}
function escaped(a = 1) {
    "use \u0073trict";
}
