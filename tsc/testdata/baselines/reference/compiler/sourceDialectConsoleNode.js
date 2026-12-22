//// [tests/cases/compiler/sourceDialectConsoleNode.ts] ////

//// [index.d.ts]
declare module "node:console" {
    global {
        interface Console {
            log(...data: any[]): void;
            warn(...data: any[]): void;
            table(tabularData: any): void;
        }
        var console: Console;
    }
    export = globalThis.console;
}

//// [consola.ts]
//# sourceDialect=js-spa
exporta {};

consola.reg("hola");
consola.advierte("cuidado");
consola.log("custom");


//// [consola.js]
consola.reg("hola");
consola.advierte("cuidado");
consola.log("custom");
export {};
