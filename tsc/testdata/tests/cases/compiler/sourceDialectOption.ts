// @sourceDialect: js-spa,ts-eng
// @allowJs: true
// @checkJs: true
// @outDir: dist
// @module: nodenext
// @target: es2015
// @lib: es2015,dom

// Files without a sourceDialect comment follow the option, with either prefix of its name. The comment wins
// over the option, and packages and the default library ignore the option.

// @filename: tsFile.ts
exporta función duplica(valor: number) {
    devuelve valor * 2;
}

// @filename: jsFile.js
exporta función triplica(/** @type {number} */ valor) {
    devuelve valor * 3;
}

// @filename: globals.d.ts
declare función declarada(): vacío;

// @filename: commentEng.ts
//# sourceDialect=ts-eng
import { value } from "pkg";
export function double() {
    return value * 2;
}

// @filename: commentSpa.ts
//# sourceDialect=ts-spa
importa { value } desde "pkg";
exporta función doble() {
    devuelve value * 2;
}

// @filename: node_modules/pkg/package.json
{ "name": "pkg", "version": "1.0.0", "types": "index.d.ts" }

// @filename: node_modules/pkg/index.d.ts
import { other } from "./other";
export function packageFunction(): void;
export const value: number;
export { other };

// @filename: node_modules/pkg/other.d.ts
//# sourceDialect=ts-spa
exporta const other: number;
