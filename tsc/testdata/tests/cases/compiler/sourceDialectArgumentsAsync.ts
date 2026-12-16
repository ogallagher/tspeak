// @target: es2015
// @lib: esnext

// @filename: spa.ts
//# sourceDialect=ts-spa
función captura(...valores: number[]) {
    devuelve asinc () => argumentos.length;
}
función ordinario(arguments: number[]) {
    devuelve asinc () => arguments.length;
}

// @filename: eng.ts
function capture(...values: number[]) {
    return async () => arguments.length;
}
function ordinary(argumentos: number[]) {
    return async () => argumentos.length;
}
