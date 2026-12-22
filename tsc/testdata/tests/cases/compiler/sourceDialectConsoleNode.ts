// @target: esnext
// @lib: esnext
// @strict: true
// @types: node

// Without lib.dom, a package such as @types/node declares the console in a global augmentation. Its members
// are core too.

// @filename: /node_modules/@types/node/index.d.ts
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

// @filename: /consola.ts
//# sourceDialect=js-spa
exporta {};

consola.reg("hola");
consola.advierte("cuidado");
consola.log("custom");
