//// [tests/cases/compiler/sourceDialectLeadingTrivia.ts] ////

//// [sourceDialectLeadingTrivia.ts]
#!/usr/bin/env node
/* A block comment. */
// A line comment.

/**
 * JSDoc.
 */
//# sourceDialect=ts-spa
const a = 1;


//// [sourceDialectLeadingTrivia.js]
#!/usr/bin/env node
"use strict";
/* A block comment. */
// A line comment.
/**
 * JSDoc.
 */
//# sourceDialect=ts-spa
const a = 1;
