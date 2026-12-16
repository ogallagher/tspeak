package scanner

import (
	"slices"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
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
		// The core package has the names of the pseudokeywords. Those that are keywords, such as `constructor`,
		// have the same meaning here, and the others, such as `arguments`, are not keywords.
		for _, name := range []string{"arguments", "as", "assert", "constructor", "eval", "from", "meta", "of", "__proto__", "target"} {
			text := dialect.PseudoKeywordSpelling(name)
			assert.Equal(t, dialect.PseudoKeywordName(text), name, "dialect %d has no spelling of %q", dialect, name)
			assert.Equal(t, dialectKeywordTable[dialect][text], textToKeyword[name], "%q, the spelling of %q", text, name)
		}
	}
}

func TestLookupKeywordInDialect(t *testing.T) {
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
		{core.SourceDialectSpa, "instanciade", ast.KindInstanceOfKeyword},
		// v8-speak 0.1.0 spells js-spa keywords with diacritics, and does not normalize them.
		{core.SourceDialectSpa, "funcion", ast.KindUnknown},
		{core.SourceDialectSpa, "funcio\u0301n", ast.KindUnknown},
		// Directives are not keywords.
		{core.SourceDialectSpa, "usa estricto", ast.KindUnknown},
		// English keywords that the dialect spells, and pseudokeywords that are identifiers, are not keywords.
		{core.SourceDialectSpa, "function", ast.KindUnknown},
		{core.SourceDialectSpa, "interface", ast.KindUnknown},
		{core.SourceDialectSpa, "dest", ast.KindUnknown},
		// Keywords that the dialect does not spell keep their English spelling.
		{core.SourceDialectSpa, "type", ast.KindTypeKeyword},
		{core.SourceDialectSpa, "readonly", ast.KindReadonlyKeyword},
		{core.SourceDialectSpa, "string", ast.KindStringKeyword},
		{core.SourceDialectSpa, "using", ast.KindUsingKeyword},
		// English, with or without a sourceDialect comment, uses textToKeyword.
		{core.SourceDialectEng, "function", ast.KindFunctionKeyword},
		{core.SourceDialectNone, "function", ast.KindFunctionKeyword},
		{core.SourceDialectEng, "función", ast.KindUnknown},
		{core.SourceDialect(255), "función", ast.KindUnknown},
	}
	for _, test := range tests {
		assert.Equal(t, lookupKeywordInDialect(test.dialect, test.text), test.expected, "dialect %d, %q", test.dialect, test.text)
	}
	assert.Equal(t, GetIdentifierTokenInDialect("función", core.SourceDialectSpa), ast.KindFunctionKeyword)
	assert.Equal(t, GetIdentifierTokenInDialect("function", core.SourceDialectSpa), ast.KindIdentifier)
}

// TestDialectKeywordTableFallback checks that each dialect's keyword table has every keyword kind of
// textToKeyword, in the dialect's spelling or else in English.
func TestDialectKeywordTableFallback(t *testing.T) {
	t.Parallel()
	for _, dialect := range nonEnglishDialects(t) {
		kinds := make(map[ast.Kind]bool)
		for _, kind := range dialectKeywordTable[dialect] {
			kinds[kind] = true
		}
		for text, kind := range textToKeyword {
			assert.Assert(t, kinds[kind], "dialect %d has no spelling of %q", dialect, text)
		}
	}
}

func TestScanDialectKeywords(t *testing.T) {
	t.Parallel()
	type token struct {
		Kind  ast.Kind
		Value string
	}
	tests := []struct {
		name     string
		text     string
		expected []token
	}{
		{
			name: "comment",
			text: "//# sourceDialect=ts-spa\nfunción f() { devuelve function; }",
			expected: []token{
				{ast.KindFunctionKeyword, "función"},
				{ast.KindIdentifier, "f"},
				{ast.KindOpenParenToken, ""},
				{ast.KindCloseParenToken, ""},
				{ast.KindOpenBraceToken, ""},
				{ast.KindReturnKeyword, "devuelve"},
				{ast.KindIdentifier, "function"},
				{ast.KindSemicolonToken, ""},
				{ast.KindCloseBraceToken, ""},
			},
		},
		{
			// The slow path of scanIdentifier, for non-ASCII identifiers and escapes.
			name: "non-ASCII and escapes",
			text: "//# sourceDialect=js-spa\nvacío estático funci\\u00f3n \\u0066unction vacíos",
			expected: []token{
				{ast.KindVoidKeyword, "vacío"},
				{ast.KindStaticKeyword, "estático"},
				{ast.KindFunctionKeyword, "función"},
				{ast.KindIdentifier, "function"},
				{ast.KindIdentifier, "vacíos"},
			},
		},
		{
			name: "English fallback",
			text: "//# sourceDialect=ts-spa\ntype readonly interfaz interface",
			expected: []token{
				{ast.KindTypeKeyword, "type"},
				{ast.KindReadonlyKeyword, "readonly"},
				{ast.KindInterfaceKeyword, "interfaz"},
				{ast.KindIdentifier, "interface"},
			},
		},
		{
			name: "English",
			text: "//# sourceDialect=ts-eng\nfunction función",
			expected: []token{
				{ast.KindFunctionKeyword, "function"},
				{ast.KindIdentifier, "función"},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			s := NewScanner()
			s.SetText(test.text)
			s.ScanSourceDialect(core.SourceDialectFamilyTS, core.SourceDialectNone)
			var tokens []token
			for kind := s.Scan(); kind != ast.KindEndOfFile; kind = s.Scan() {
				value := ""
				if kind == ast.KindIdentifier || ast.IsKeywordKind(kind) {
					value = s.TokenValue()
				}
				tokens = append(tokens, token{kind, value})
			}
			assert.DeepEqual(t, tokens, test.expected)
		})
	}
}

func TestScanSourceDialectDefault(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		text           string
		family         core.SourceDialectFamily
		defaultDialect core.SourceDialect
		expected       core.SourceDialect
		keyword        ast.Kind
	}{
		{"default", "función", core.SourceDialectFamilyTS, core.SourceDialectSpa, core.SourceDialectSpa, ast.KindFunctionKeyword},
		{"comment wins", "//# sourceDialect=ts-eng\nfunción", core.SourceDialectFamilyTS, core.SourceDialectSpa, core.SourceDialectEng, ast.KindIdentifier},
		{"unknown comment", "//# sourceDialect=ts-xyz\nfunción", core.SourceDialectFamilyTS, core.SourceDialectSpa, core.SourceDialectSpa, ast.KindFunctionKeyword},
		{"no default", "función", core.SourceDialectFamilyJS, core.SourceDialectNone, core.SourceDialectNone, ast.KindIdentifier},
		{"no family", "función", core.SourceDialectFamilyNone, core.SourceDialectSpa, core.SourceDialectNone, ast.KindIdentifier},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			s := NewScanner()
			s.SetOnError(func(*diagnostics.Message, int, int, ...any) {})
			s.SetText(test.text)
			s.ScanSourceDialect(test.family, test.defaultDialect)
			assert.Equal(t, s.SourceDialect(), test.expected)
			assert.Equal(t, s.Scan(), test.keyword)
		})
	}
}
