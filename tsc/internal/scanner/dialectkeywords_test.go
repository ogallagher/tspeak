package scanner

import (
	"slices"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"gotest.tools/v3/assert"
)

// nonEnglishDialects returns every dialect that a TS file accepts, other than English.
func nonEnglishDialects(t *testing.T) []core.SourceDialect {
	t.Helper()
	var dialects []core.SourceDialect
	for _, name := range core.SourceDialectFamilyTS.DialectNames() {
		dialect := core.SourceDialectFamilyTS.ParseDialectName(name)
		assert.Assert(t, dialect != core.SourceDialectNone, name)
		if dialect != core.SourceDialectEng && !slices.Contains(dialects, dialect) {
			dialects = append(dialects, dialect)
		}
	}
	assert.Assert(t, len(dialects) > 0)
	return dialects
}

// TestDialectKeywordTables checks the generated tables against the scanner. The generator runs the same
// checks against v8-speak, but this also catches a later change to textToKeyword, such as a new TS keyword
// that a dialect word now collides with.
func TestDialectKeywordTables(t *testing.T) {
	t.Parallel()
	for _, dialect := range nonEnglishDialects(t) {
		assert.Assert(t, int(dialect) < len(dialectTextToKeyword) && dialectTextToKeyword[dialect] != nil, "dialect %d has no keyword table", dialect)
		assert.Assert(t, int(dialect) < len(dialectTextToIdentifierName) && dialectTextToIdentifierName[dialect] != nil, "dialect %d has no identifier table", dialect)
		assert.Assert(t, int(dialect) < len(dialectTextToDirective) && dialectTextToDirective[dialect] != nil, "dialect %d has no directive table", dialect)

		englishKinds := make(map[ast.Kind]bool)
		for _, kind := range textToKeyword {
			englishKinds[kind] = true
		}
		for text, kind := range dialectTextToKeyword[dialect] {
			assert.Assert(t, englishKinds[kind], "%q maps to %v, which is not in textToKeyword", text, kind)
			if englishKind, ok := textToKeyword[text]; ok {
				assert.Equal(t, englishKind, kind, "%q is an English keyword with another meaning", text)
			}
		}
		for text, name := range dialectTextToIdentifierName[dialect] {
			_, isEnglishKeyword := textToKeyword[name]
			assert.Assert(t, !isEnglishKeyword, "%q maps to the identifier %q, which is a keyword in textToKeyword", text, name)
			if text != name {
				_, ok := textToKeyword[text]
				assert.Assert(t, !ok, "%q is an English keyword", text)
			}
			_, ok := dialectTextToKeyword[dialect][text]
			assert.Assert(t, !ok, "%q is both a keyword and an identifier", text)
		}
		directives := make(map[string]bool)
		for text, directive := range dialectTextToDirective[dialect] {
			assert.Assert(t, directive == "use strict" || directive == "use asm", "%q maps to the unknown directive %q", text, directive)
			assert.Assert(t, !directives[directive], "two spellings of %q", directive)
			directives[directive] = true
		}
		assert.Assert(t, directives["use strict"], "dialect %d has no spelling of \"use strict\"", dialect)
	}
}

func TestLookupDialectKeyword(t *testing.T) {
	t.Parallel()
	tests := []struct {
		dialect  core.SourceDialect
		text     string
		expected ast.Kind
	}{
		{core.SourceDialectSpa, "función", ast.KindFunctionKeyword},
		{core.SourceDialectSpa, "continúa", ast.KindContinueKeyword},
		{core.SourceDialectSpa, "const", ast.KindConstKeyword},
		{core.SourceDialectSpa, "interfaz", ast.KindInterfaceKeyword},
		{core.SourceDialectSpa, "de", ast.KindOfKeyword},
		{core.SourceDialectSpa, "constructor", ast.KindConstructorKeyword},
		{core.SourceDialectSpa, "afirma", ast.KindAssertKeyword},
		// v8-speak 0.1.0 spells js-spa keywords with diacritics.
		{core.SourceDialectSpa, "funcion", ast.KindUnknown},
		// Directives are not keywords.
		{core.SourceDialectSpa, "usa estricto", ast.KindUnknown},
		// English keywords and pseudokeywords that are identifiers are not dialect keywords.
		{core.SourceDialectSpa, "function", ast.KindUnknown},
		{core.SourceDialectSpa, "dest", ast.KindUnknown},
		// English has no dialect table.
		{core.SourceDialectEng, "function", ast.KindUnknown},
		{core.SourceDialectNone, "function", ast.KindUnknown},
		{core.SourceDialect(255), "función", ast.KindUnknown},
	}
	for _, test := range tests {
		assert.Equal(t, lookupDialectKeyword(test.dialect, test.text), test.expected, "dialect %d, %q", test.dialect, test.text)
	}
	assert.Equal(t, dialectTextToIdentifierName[core.SourceDialectSpa]["dest"], "target")
	assert.Equal(t, dialectTextToDirective[core.SourceDialectSpa]["usa estricto"], "use strict")
	assert.Equal(t, dialectTextToDirective[core.SourceDialectSpa]["usa asm"], "use asm")
	assert.Equal(t, dialectTextToDirective[core.SourceDialectSpa]["use strict"], "")
}
