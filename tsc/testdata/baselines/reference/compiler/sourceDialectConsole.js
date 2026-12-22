//// [tests/cases/compiler/sourceDialectConsole.ts] ////

//// [consola.ts]
//# sourceDialect=js-spa
exporta {};

consola.reg("hola");
consola.advierte("cuidado");
consola.error("mal");
consola.log("custom");


//// [consola.js]
consola.reg("hola");
consola.advierte("cuidado");
consola.error("mal");
consola.log("custom");
export {};
