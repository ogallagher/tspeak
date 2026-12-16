//// [tests/cases/compiler/sourceDialectOption.ts] ////

//// [tsFile.ts]
exporta función duplica(valor: number) {
    devuelve valor * 2;
}

//// [jsFile.js]
exporta función triplica(/** @type {number} */ valor) {
    devuelve valor * 3;
}

//// [globals.d.ts]
declare función declarada(): vacío;

//// [commentEng.ts]
//# sourceDialect=ts-eng
import { value } from "pkg";
export function double() {
    return value * 2;
}

//// [commentSpa.ts]
//# sourceDialect=ts-spa
importa { value } desde "pkg";
exporta función doble() {
    devuelve value * 2;
}

//// [package.json]
{ "name": "pkg", "version": "1.0.0", "types": "index.d.ts" }

//// [index.d.ts]
import { other } from "./other";
export function packageFunction(): void;
export const value: number;
export { other };

//// [other.d.ts]
//# sourceDialect=ts-spa
exporta const other: number;


//// [tsFile.js]
"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.duplica = duplica;
function duplica(valor) {
    return valor * 2;
}
//// [jsFile.js]
"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.triplica = triplica;
function triplica(/** @type {number} */ valor) {
    return valor * 3;
}
//// [commentEng.js]
"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.double = double;
//# sourceDialect=ts-eng
const pkg_1 = require("pkg");
function double() {
    return pkg_1.value * 2;
}
//// [commentSpa.js]
"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.doble = doble;
//# sourceDialect=ts-spa
const pkg_1 = require("pkg");
function doble() {
    return pkg_1.value * 2;
}
