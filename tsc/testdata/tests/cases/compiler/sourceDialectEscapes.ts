// @noEmit: true

// @filename: escapes.ts
//# sourceDialect=ts-spa
// An escaped keyword is an error, as in English.
funci\u00f3n f() {}
// An escape that spells a keyword in a property name or in a longer identifier is fine.
const funci\u00f3n2 = { funci\u00f3n: 1 };
// An escaped English keyword is an identifier.
const \u0066unction = funci\u00f3n2.funci\u00f3n;

// @filename: normalization.ts
//# sourceDialect=ts-spa
// Keywords are not normalized: "función" (o + U+0301) is an identifier, as in v8-speak.
const función = 1;
