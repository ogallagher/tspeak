// @strict: true
// @target: esnext
// @module: esnext
// @moduleResolution: bundler
// @resolveJsonModule: true
// @noEmit: true

// @filename: datos.json
{ "valor": 1 }

// @filename: target.ts
//# sourceDialect=ts-spa
función Objetivo() {
    devuelve nuevo.target;
}

// @filename: targetEng.ts
function Target() {
    return new.dest;
}

// @filename: meta.ts
//# sourceDialect=ts-spa
exporta const m = importa.metadatos;

// @filename: of.ts
//# sourceDialect=ts-spa
por (const x of [1]) {}

// @filename: from.ts
//# sourceDialect=ts-spa
importa { valor } from "./datos.json";

// @filename: as.ts
//# sourceDialect=ts-spa
importa { valor as v } desde "./datos.json";

// @filename: afirma.ts
//# sourceDialect=ts-spa
importa datos desde "./datos.json" afirma { type: "json" };
exporta const dinámico = importa("./datos.json", { afirma: { type: "json" } });
// The English spelling is an unknown option, not import assertions.
exporta const inglés = importa("./datos.json", { assert: { type: "json" } });

// @filename: assert.ts
//# sourceDialect=ts-spa
importa datos desde "./datos.json" assert { type: "json" };

// @filename: assertEng.ts
export const dynamic = import("./datos.json", { assert: { type: "json" } });

// @filename: constructor.ts
//# sourceDialect=ts-spa
clase Generador {
    *constructor() {}
}
clase Accesor {
    lee constructor() { devuelve 1; }
}
clase Campo {
    "constructor" = 1;
}
clase Parametro {
    constructor(público constructor: number) {}
}
