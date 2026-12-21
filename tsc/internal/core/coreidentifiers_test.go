package core

import (
	"slices"
	"testing"

	"gotest.tools/v3/assert"
)

func TestCoreIdentifiersSymbolName(t *testing.T) {
	t.Parallel()
	const propertyKey = CoreIdentifierCategoryProtocol
	const memberKey = CoreIdentifierCategoryProtocol | CoreIdentifierCategoryObjectPrototype
	tests := []struct {
		dialect    SourceDialect
		text       string
		categories CoreIdentifierCategory
		expected   string
	}{
		{SourceDialectSpa, "materializaEnt", CoreIdentifierCategoryGlobal, "parseInt"},
		{SourceDialectSpa, "Arreglo", CoreIdentifierCategoryGlobal, "Array"},
		{SourceDialectSpa, "JSON", CoreIdentifierCategoryGlobal, "JSON"},
		{SourceDialectSpa, "parseInt", CoreIdentifierCategoryGlobal, CustomName("parseInt")},
		// Not core identifiers, or not core as globals.
		{SourceDialectSpa, "Record", CoreIdentifierCategoryGlobal, "Record"},
		{SourceDialectSpa, "longitud", CoreIdentifierCategoryGlobal, "longitud"},
		{SourceDialectSpa, "length", CoreIdentifierCategoryGlobal, "length"},
		{SourceDialectSpa, "valor", CoreIdentifierCategoryGlobal, "valor"},
		// Property keys.
		{SourceDialectSpa, "valor", propertyKey, "value"},
		{SourceDialectSpa, "value", propertyKey, CustomName("value")},
		{SourceDialectSpa, "aCadena", propertyKey, "aCadena"},
		{SourceDialectSpa, "aCadena", memberKey, "toString"},
		{SourceDialectSpa, "constructor", memberKey, "constructor"},
		{SourceDialectSpa, "nombre", memberKey, "nombre"},
		{SourceDialectSpa, "nombre", memberKey | CoreIdentifierCategoryFunction, "name"},
		{SourceDialectSpa, "Arreglo", memberKey, "Arreglo"},
		// Names that are English keywords take the spelling of the keyword.
		{SourceDialectSpa, "devuelve", propertyKey, "return"},
		{SourceDialectSpa, "ten", propertyKey, "get"},
		{SourceDialectSpa, "defecto", CoreIdentifierCategoryModule, "default"},
		{SourceDialectSpa, "default", CoreIdentifierCategoryModule, CustomName("default")},
		{SourceDialectSpa, "valor", CoreIdentifierCategoryNone, "valor"},
		// English keeps every text as is.
		{SourceDialectNone, "parseInt", CoreIdentifierCategoryGlobal, "parseInt"},
		{SourceDialectEng, "materializaEnt", CoreIdentifierCategoryGlobal, "materializaEnt"},
		{SourceDialect(255), "parseInt", CoreIdentifierCategoryGlobal, "parseInt"},
		{SourceDialect(-1), "parseInt", CoreIdentifierCategoryGlobal, "parseInt"},
	}
	identifiers := BuiltinCoreIdentifiers()
	for _, test := range tests {
		assert.Equal(t, identifiers.SymbolName(test.dialect, test.text, test.categories), test.expected, "dialect %d, %q", test.dialect, test.text)
		// Text is the inverse, so that printed keys read back as the same symbol names.
		assert.Equal(t, identifiers.Text(test.dialect, test.expected, test.categories), test.text, "Text of dialect %d, %q", test.dialect, test.expected)
	}
	assert.Equal(t, WithoutCustomNamePrefix(CustomName("parseInt")), "parseInt")
	assert.Equal(t, WithoutCustomNamePrefix("parseInt"), "parseInt")
}

func TestCoreIdentifiersSpelling(t *testing.T) {
	t.Parallel()
	identifiers := BuiltinCoreIdentifiers()
	assert.Equal(t, identifiers.Name(SourceDialectSpa, "longitud"), "length")
	assert.Equal(t, identifiers.Name(SourceDialectSpa, "length"), "")
	assert.Equal(t, identifiers.Name(SourceDialectEng, "longitud"), "longitud")
	assert.Equal(t, identifiers.Spelling(SourceDialectSpa, "length"), "longitud")
	assert.Equal(t, identifiers.Spelling(SourceDialectSpa, "Record"), "Record")
	assert.Equal(t, identifiers.Spelling(SourceDialectNone, "length"), "length")
	assert.Assert(t, identifiers.IsRespelled(SourceDialectSpa, "length"))
	assert.Assert(t, !identifiers.IsRespelled(SourceDialectSpa, "JSON"))
	assert.Assert(t, !identifiers.IsRespelled(SourceDialectEng, "length"))
}

// TestCoreIdentifiersTables checks that each non-English dialect spells every core identifier once, and in
// the same way as the pseudokeyword of the same name where that is one word.
func TestCoreIdentifiersTables(t *testing.T) {
	t.Parallel()
	identifiers := BuiltinCoreIdentifiers()
	for i := range sourceDialectSuffixes {
		dialect := SourceDialect(i)
		if dialect.IsEnglish() {
			continue
		}
		assert.Assert(t, i < len(identifiers.nameToText), "dialect %d is missing a table", dialect)
		assert.Assert(t, len(identifiers.nameToText[i]) != 0)
		assert.Equal(t, len(identifiers.textToName[i]), len(identifiers.nameToText[i]))
		for name, text := range identifiers.nameToText[i] {
			assert.Equal(t, identifiers.Name(dialect, text), name)
		}
		for name := range identifiers.categories {
			_, ok := identifiers.nameToText[i][name]
			assert.Assert(t, ok, "dialect %d does not spell %q", dialect, name)
		}
		for _, name := range []string{"arguments", "assert", "constructor", "eval", "__proto__"} {
			assert.Equal(t, identifiers.Spelling(dialect, name), dialect.PseudoKeywordSpelling(name))
		}
	}
}

func TestGlobalSymbolName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		dialect    SourceDialect
		text       string
		symbolName string
	}{
		{SourceDialectNone, "parseInt", "parseInt"},
		{SourceDialectEng, "materializaEnt", "materializaEnt"},
		{SourceDialectSpa, "materializaEnt", "parseInt"},
		{SourceDialectSpa, "parseInt", CustomName("parseInt")},
		{SourceDialectSpa, "Error", "Error"},
		{SourceDialectSpa, "Record", "Record"},
		// A core identifier, but not a global.
		{SourceDialectSpa, "longitud", "longitud"},
		{SourceDialectSpa, "length", "length"},
	}
	for _, test := range tests {
		if got := test.dialect.GlobalSymbolName(test.text); got != test.symbolName {
			t.Errorf("GlobalSymbolName(%v, %q) = %q, expected %q", test.dialect, test.text, got, test.symbolName)
		}
		if got := test.dialect.GlobalText(test.symbolName); got != test.text {
			t.Errorf("GlobalText(%v, %q) = %q, expected %q", test.dialect, test.symbolName, got, test.text)
		}
	}
}

// TestCoreIdentifiersTextRoundTrip checks that every core identifier, in each place where it can be core,
// reads back from the text that Text gives for it, also when it is a custom name.
func TestCoreIdentifiersTextRoundTrip(t *testing.T) {
	t.Parallel()
	identifiers := BuiltinCoreIdentifiers()
	allCategories := CoreIdentifierCategoryGlobal | CoreIdentifierCategoryProtocol | CoreIdentifierCategoryObjectPrototype | CoreIdentifierCategoryFunction | CoreIdentifierCategoryModule
	for name := range identifiers.Names(allCategories) {
		categories := identifiers.Categories(name)
		for _, symbolName := range []string{name, CustomName(name)} {
			if symbolName != name && !identifiers.IsRespelled(SourceDialectSpa, name) {
				continue
			}
			text := identifiers.Text(SourceDialectSpa, symbolName, categories)
			if got := identifiers.SymbolName(SourceDialectSpa, text, categories); got != symbolName {
				t.Errorf("SymbolName(spa, Text(spa, %q) = %q) = %q", symbolName, text, got)
			}
		}
	}
}

func TestCoreIdentifierNames(t *testing.T) {
	t.Parallel()
	names := slices.Collect(BuiltinCoreIdentifiers().Names(CoreIdentifierCategoryGlobal))
	if !slices.Contains(names, "parseInt") || slices.Contains(names, "then") {
		t.Errorf("got globals %v", names)
	}
}
