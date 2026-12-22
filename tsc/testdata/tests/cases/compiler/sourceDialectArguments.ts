// @allowJs: true
// @checkJs: true
// @strict: true
// @target: esnext
// @noEmit: true

// @filename: spa.ts
//# sourceDialect=ts-spa
función declaración() {
    const flecha = () => argumentos[1];
    devuelve argumentos.longitud + flecha();
}
const expresión = función () { devuelve argumentos[0]; };
clase Clase {
    constructor() { argumentos.longitud; }
    método() { devuelve argumentos; }
    ten valor() { devuelve argumentos.longitud; }
}

// A property name is as written.
función propiedades() {
    const caja = { argumentos };
    const largo: number = caja.argumentos.longitud;
    caja.arguments;
    devuelve { argumentos: 1 }.argumentos + largo;
}

// The English spelling is an ordinary name.
función parámetro(arguments: string) {
    devuelve arguments.recorta();
}
función local() {
    const arguments = "a";
    devuelve () => arguments.recorta();
}
función libre() {
    devuelve arguments;
}

// @filename: spaErrors.ts
//# sourceDialect=ts-spa
función parámetroEstricto(argumentos: number) {}
función evalEstricto(eval: number) {}
función asigna() {
    argumentos = 1;
    argumentos++;
}
función campo() {
    devuelve clase {
        x = argumentos;
    };
}
argumentos;

// @filename: spa.js
//# sourceDialect=js-spa
// A function that uses the arguments object can have a tag for parameters that it does not declare.
/** @param {...number} valores */
función variadica() {
    devuelve argumentos.longitud;
}
/** @param {...number} valores */
función noVariadica() {
    devuelve 1;
}

// @filename: eng.js
/** @param {...number} values */
function variadic() {
    return arguments.length;
}
/** @param {...number} values */
function notVariadic() {
    return 1;
}

// @filename: eng.ts
function english() {
    return arguments.length;
}
function spanishName(argumentos: number) {
    return argumentos.toFixed();
}
function free() {
    return argumentos;
}
