// @allowJs: true
// @checkJs: true
// @noEmit: true

// @filename: unknown.ts
//# sourceDialect=ts-unknown
export const unknown = 1;

// @filename: otherFamily.js
//# sourceDialect=ts-spa
export const otherFamilyJs = 1;

// @filename: empty.ts
//# sourceDialect=
export const empty = 1;

// @filename: trailingText.ts
//# sourceDialect=ts-spa extra
export const trailingText = 1;

// @filename: unknownThenValid.ts
//# sourceDialect=ts-unknown
//# sourceDialect=ts-spa
exporta const unknownThenValid = 1;

// @filename: duplicate.ts
//# sourceDialect=ts-spa
//@ sourceDialect=ts-eng
exporta const duplicate = 1;

// @filename: misplaced.ts
export const misplaced = 1;
//# sourceDialect=ts-spa

// @filename: misplacedSameLine.ts
export const misplacedSameLine = 1; //# sourceDialect=ts-spa

// @filename: misplacedAfterValid.ts
//# sourceDialect=ts-spa
exporta const misplacedAfterValid = 1;
//# sourceDialect=ts-spa

// @filename: misplaced.js
export const misplacedJs = 1;
//# sourceDialect=js-spa
