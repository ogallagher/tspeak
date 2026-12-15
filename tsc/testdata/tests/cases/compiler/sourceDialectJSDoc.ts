// @allowJs: true
// @checkJs: true
// @strict: true
// @noEmit: true

// @filename: jsdoc.js
//# sourceDialect=js-spa
/**
 * @param {(n: number) => vacío} retorno
 * @param {string | nulo} texto
 * @returns {cierto}
 */
función llama(retorno, texto) {
    retorno(texto === nulo ? 0 : texto.length);
    devuelve cierto;
}

// English keywords are identifiers in JSDoc types too.
/** @type {void} */
const englishKeyword = undefined;

// The closure-style function type is not supported in either dialect. The checker also maps the English
// name `function` in a JSDoc type to Function by its text, which `función` does not match.
/** @type {función(number): vacío} */
const closure = (n) => {};

// @filename: jsdocEng.js
/** @type {function(number): void} */
const closureEng = (n) => {};

// @filename: jsdoc.ts
//# sourceDialect=ts-spa
/**
 * @deprecated
 * @param {(n: number) => vacío} retorno
 */
exporta función vieja(retorno: (n: number) => vacío) {}
vieja(() => {});
