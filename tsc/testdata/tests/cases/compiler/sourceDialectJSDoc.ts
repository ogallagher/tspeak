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
    retorno(texto === nulo ? 0 : texto.longitud);
    devuelve cierto;
}

// English keywords are identifiers in JSDoc types too.
/** @type {void} */
const englishKeyword = indefinido;

// The lowercase JSDoc type name `function` is a keyword spelling, so `función` is the Function type here.
/** @type {función} */
const spanishFunction = () => {};
/** @type {function} */
const englishFunction = () => {};

// The closure-style function type is not supported in either dialect.
/** @type {función(number): vacío} */
const closure = (n) => {};

// @filename: jsdocEng.js
/** @type {function(number): void} */
const closureEng = (n) => {};
/** @type {function} */
const functionEng = () => {};
/** @type {función} */
const functionSpa = () => {};

// @filename: jsdoc.ts
//# sourceDialect=ts-spa
/**
 * @deprecated
 * @param {(n: number) => vacío} retorno
 */
exporta función vieja(retorno: (n: number) => vacío) {}
vieja(() => {});
