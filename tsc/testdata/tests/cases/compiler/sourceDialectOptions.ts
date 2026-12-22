// @target: esnext
// @lib: esnext
// @strict: true

// Builtins read options and array-likes in the caller's spelling. Object literals keep their keys as
// written, so a key spelled the way its declaring file writes a builtin option matches that option.

// @filename: opciones.ts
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

// @filename: ingles.ts
// js-eng uses the canonical names, and the js-spa spellings are ordinary keys there.
new Intl.DateTimeFormat("es", { timeZone: "UTC" });
new Intl.DateTimeFormat("es", { zonaHoraria: "UTC" });
