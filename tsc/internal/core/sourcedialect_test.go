package core

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestSourceDialectPseudoKeywords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		dialect  SourceDialect
		text     string
		expected string
	}{
		{SourceDialectSpa, "argumentos", "arguments"},
		{SourceDialectSpa, "dest", "target"},
		{SourceDialectSpa, "afirma", "assert"},
		{SourceDialectSpa, "eval", "eval"},
		{SourceDialectSpa, "constructor", "constructor"},
		// English spellings that the dialect spells differently, directives and other words are ordinary names.
		{SourceDialectSpa, "arguments", ""},
		{SourceDialectSpa, "target", ""},
		{SourceDialectSpa, "usa estricto", ""},
		{SourceDialectSpa, "nombre", ""},
		// English returns the text as is.
		{SourceDialectNone, "arguments", "arguments"},
		{SourceDialectEng, "arguments", "arguments"},
		{SourceDialectEng, "argumentos", "argumentos"},
		{SourceDialect(255), "arguments", ""},
	}
	for _, test := range tests {
		assert.Equal(t, test.dialect.PseudoKeywordName(test.text), test.expected, "dialect %d, %q", test.dialect, test.text)
	}

	assert.Equal(t, SourceDialectSpa.PseudoKeywordSpelling("target"), "dest")
	assert.Equal(t, SourceDialectSpa.PseudoKeywordSpelling("meta"), "meta")
	assert.Equal(t, SourceDialectEng.PseudoKeywordSpelling("target"), "target")
	assert.Equal(t, SourceDialectNone.PseudoKeywordSpelling("target"), "target")
	assert.DeepEqual(t, PseudoKeywordSpellings("arguments"), []string{"arguments", "argumentos"})
	assert.DeepEqual(t, PseudoKeywordSpellings("eval"), []string{"eval"})
}

func TestSourceDialectIsValid(t *testing.T) {
	t.Parallel()
	for _, dialect := range []SourceDialect{SourceDialectNone, SourceDialectEng, SourceDialectSpa} {
		assert.Assert(t, dialect.IsValid(), "dialect %d", dialect)
	}
	for _, dialect := range []SourceDialect{-1, 255} {
		assert.Assert(t, !dialect.IsValid(), "dialect %d", dialect)
		assert.Equal(t, dialect.PseudoKeywordName("arguments"), "")
		assert.Equal(t, dialect.PseudoKeywordSpelling("arguments"), "arguments")
	}
}

func TestSourceDialectDirectives(t *testing.T) {
	t.Parallel()
	assert.Equal(t, SourceDialectSpa.DirectiveText("usa estricto"), "use strict")
	assert.Equal(t, SourceDialectSpa.DirectiveText("usa asm"), "use asm")
	assert.Equal(t, SourceDialectSpa.DirectiveText("use strict"), "")
	assert.Equal(t, SourceDialectSpa.DirectiveText("argumentos"), "")
	assert.Equal(t, SourceDialectNone.DirectiveText("use strict"), "use strict")
	assert.Equal(t, SourceDialectEng.DirectiveText("usa estricto"), "usa estricto")
}

// TestSourceDialectTables checks that each non-English dialect has the generated tables, and spells each
// name once.
func TestSourceDialectTables(t *testing.T) {
	t.Parallel()
	for i := range sourceDialectSuffixes {
		dialect := SourceDialect(i)
		if dialect == SourceDialectNone || dialect == SourceDialectEng {
			continue
		}
		for _, tables := range [][]map[string]string{dialectTextToPseudoKeyword[:], dialectTextToDirective[:]} {
			assert.Assert(t, i < len(tables) && tables[i] != nil, "dialect %d is missing a table", dialect)
			names := make(map[string]bool)
			for text, name := range tables[i] {
				assert.Assert(t, !names[name], "dialect %d spells %q twice, once as %q", dialect, name, text)
				names[name] = true
			}
		}
		assert.Assert(t, dialect.PseudoKeywordSpelling("arguments") != "")
		assert.Equal(t, len(dialectTextToPseudoKeyword[i]), len(dialectTextToPseudoKeyword[SourceDialectSpa]))
		assert.Equal(t, len(dialectTextToDirective[i]), len(dialectTextToDirective[SourceDialectSpa]))
	}
}
