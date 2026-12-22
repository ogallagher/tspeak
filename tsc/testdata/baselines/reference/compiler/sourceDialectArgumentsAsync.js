//// [tests/cases/compiler/sourceDialectArgumentsAsync.ts] ////

//// [spa.ts]
//# sourceDialect=ts-spa
función captura(...valores: number[]) {
    devuelve asinc () => argumentos.longitud;
}
función ordinario(arguments: number[]) {
    devuelve asinc () => arguments.longitud;
}

//// [eng.ts]
function capture(...values: number[]) {
    return async () => arguments.length;
}
function ordinary(argumentos: number[]) {
    return async () => argumentos.length;
}


//// [spa.js]
"use strict";
var __awaiter = (this && this.__awaiter) || function (thisArg, _arguments, P, generator) {
    function adopt(value) { return value instanceof P ? value : new P(function (resolve) { resolve(value); }); }
    return new (P || (P = Promise))(function (resolve, reject) {
        function fulfilled(value) { try { step(generator.next(value)); } catch (e) { reject(e); } }
        function rejected(value) { try { step(generator["throw"](value)); } catch (e) { reject(e); } }
        function step(result) { result.done ? resolve(result.value) : adopt(result.value).then(fulfilled, rejected); }
        step((generator = generator.apply(thisArg, _arguments || [])).next());
    });
};
//# sourceDialect=ts-spa
function captura(...valores) {
    return () => {
        var arguments_1 = arguments;
        return __awaiter(this, void 0, void 0, function* () { return arguments_1.longitud; });
    };
}
function ordinario(arguments) {
    return () => __awaiter(this, void 0, void 0, function* () { return arguments.longitud; });
}
//// [eng.js]
"use strict";
var __awaiter = (this && this.__awaiter) || function (thisArg, _arguments, P, generator) {
    function adopt(value) { return value instanceof P ? value : new P(function (resolve) { resolve(value); }); }
    return new (P || (P = Promise))(function (resolve, reject) {
        function fulfilled(value) { try { step(generator.next(value)); } catch (e) { reject(e); } }
        function rejected(value) { try { step(generator["throw"](value)); } catch (e) { reject(e); } }
        function step(result) { result.done ? resolve(result.value) : adopt(result.value).then(fulfilled, rejected); }
        step((generator = generator.apply(thisArg, _arguments || [])).next());
    });
};
function capture(...values) {
    return () => {
        var arguments_1 = arguments;
        return __awaiter(this, void 0, void 0, function* () { return arguments_1.length; });
    };
}
function ordinary(argumentos) {
    return () => __awaiter(this, void 0, void 0, function* () { return argumentos.length; });
}
