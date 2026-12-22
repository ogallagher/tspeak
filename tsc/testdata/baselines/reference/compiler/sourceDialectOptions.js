//// [tests/cases/compiler/sourceDialectOptions.ts] ////

//// [opciones.ts]
//# sourceDialect=js-spa
exporta {};

const formato = nuevo Intl.FormatoFechaHora("es", { zonaHoraria: "UTC", estiloFecha: "short" });
const zona: string = formato.opcionesResueltas().zonaHoraria;
const opciones = { zonaHoraria: "UTC" };
nuevo Intl.FormatoFechaHora("es", opciones);
const declaradas: Intl.DateTimeFormatOptions = { horas12: cierto };
const horas12: boolean | undefined = declaradas.horas12;
const números = nuevo Intl.FormatoNúmero("es", { estilo: "currency", moneda: "EUR", máximoDígitosFracción: 2 });
const conCausa = nuevo Error("x", { causa: 1 });
const causa: unknown = conCausa.causa;
const deArrayLike: number[] = Arreglo.desde({ longitud: 2 }, (_, i) => i);
const crudo: string = Cadena.crudo({ crudo: ["a", "b"] }, 1);

// Errors: an option spelled the English way is a custom name, and option types are checked.
nuevo Intl.FormatoFechaHora("es", { timeZone: "UTC" });
nuevo Intl.FormatoFechaHora("es", { zonaHoraria: 1 });
nuevo Intl.FormatoFechaHora("es", { estiloFecha: "corto" });
Arreglo.desde({ length: 2 });

//// [ingles.ts]
// js-eng uses the canonical names, and the js-spa spellings are ordinary keys there.
new Intl.DateTimeFormat("es", { timeZone: "UTC" });
new Intl.DateTimeFormat("es", { zonaHoraria: "UTC" });


//// [opciones.js]
const formato = new Intl.FormatoFechaHora("es", { zonaHoraria: "UTC", estiloFecha: "short" });
const zona = formato.opcionesResueltas().zonaHoraria;
const opciones = { zonaHoraria: "UTC" };
new Intl.FormatoFechaHora("es", opciones);
const declaradas = { horas12: true };
const horas12 = declaradas.horas12;
const números = new Intl.FormatoNúmero("es", { estilo: "currency", moneda: "EUR", máximoDígitosFracción: 2 });
const conCausa = new Error("x", { causa: 1 });
const causa = conCausa.causa;
const deArrayLike = Arreglo.desde({ longitud: 2 }, (_, i) => i);
const crudo = Cadena.crudo({ crudo: ["a", "b"] }, 1);
// Errors: an option spelled the English way is a custom name, and option types are checked.
new Intl.FormatoFechaHora("es", { timeZone: "UTC" });
new Intl.FormatoFechaHora("es", { zonaHoraria: 1 });
new Intl.FormatoFechaHora("es", { estiloFecha: "corto" });
Arreglo.desde({ length: 2 });
export {};
//// [ingles.js]
"use strict";
// js-eng uses the canonical names, and the js-spa spellings are ordinary keys there.
new Intl.DateTimeFormat("es", { timeZone: "UTC" });
new Intl.DateTimeFormat("es", { zonaHoraria: "UTC" });
