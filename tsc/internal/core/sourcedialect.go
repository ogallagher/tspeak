package core

import (
	"slices"
	"strings"
)

// SourceDialect is the natural language that a source file's keywords are written in. A file selects it
// with a magic comment, such as `//# sourceDialect=ts-spa`, before its first token, as in v8-speak.
type SourceDialect uint8

const (
	// SourceDialectNone means that the file has no sourceDialect comment.
	SourceDialectNone SourceDialect = iota
	SourceDialectEng
	SourceDialectSpa
)

var sourceDialectSuffixes = [...]string{
	SourceDialectEng: "eng",
	SourceDialectSpa: "spa",
}

// SourceDialectFamily decides which dialect names a file accepts: JS files accept "js-" names, and TS files
// accept "ts-" and "js-" names.
type SourceDialectFamily uint8

const (
	// SourceDialectFamilyNone means that the file ignores sourceDialect comments.
	SourceDialectFamilyNone SourceDialectFamily = iota
	SourceDialectFamilyJS
	SourceDialectFamilyTS
)

// GetSourceDialectFamily returns the family of dialect names that a file of this script kind accepts.
func GetSourceDialectFamily(scriptKind ScriptKind) SourceDialectFamily {
	switch scriptKind {
	case ScriptKindJS, ScriptKindJSX:
		return SourceDialectFamilyJS
	case ScriptKindTS, ScriptKindTSX:
		return SourceDialectFamilyTS
	}
	return SourceDialectFamilyNone
}

// prefixes returns the prefixes of the dialect names that this family accepts. TS files also accept JS
// dialect names, since TS is a superset of JS.
func (f SourceDialectFamily) prefixes() []string {
	switch f {
	case SourceDialectFamilyJS:
		return []string{"js-"}
	case SourceDialectFamilyTS:
		return []string{"ts-", "js-"}
	}
	panic("SourceDialectFamilyNone has no dialect names")
}

// ParseDialectName returns the dialect that has the given name, such as "ts-spa", if this family accepts
// it, or SourceDialectNone.
func (f SourceDialectFamily) ParseDialectName(name string) SourceDialect {
	for _, prefix := range f.prefixes() {
		suffix, ok := strings.CutPrefix(name, prefix)
		if !ok {
			continue
		}
		for dialect, s := range sourceDialectSuffixes {
			if dialect != int(SourceDialectNone) && s == suffix {
				return SourceDialect(dialect)
			}
		}
	}
	return SourceDialectNone
}

// DialectNames returns the names of all dialects that this family accepts.
func (f SourceDialectFamily) DialectNames() []string {
	var names []string
	for _, prefix := range f.prefixes() {
		for dialect := SourceDialectNone + 1; int(dialect) < len(sourceDialectSuffixes); dialect++ {
			names = append(names, prefix+sourceDialectSuffixes[dialect])
		}
	}
	return names
}

// PseudoKeywordName returns the English name of the pseudokeyword that text spells in this dialect, such as
// "arguments" for "argumentos", or "" if text is an ordinary name. English returns every text as is, so
// compare the result with a name, such as `dialect.PseudoKeywordName(text) == "arguments"`.
func (d SourceDialect) PseudoKeywordName(text string) string {
	return d.englishText(dialectTextToPseudoKeyword[:], text)
}

// DirectiveText returns the English text of the directive that text, the contents of a string literal as
// written in the source, spells in this dialect, such as "use strict" for "usa estricto", or "" if it is an
// ordinary string. English returns every text as is, like PseudoKeywordName.
func (d SourceDialect) DirectiveText(text string) string {
	return d.englishText(dialectTextToDirective[:], text)
}

func (d SourceDialect) englishText(tables []map[string]string, text string) string {
	if d == SourceDialectNone || d == SourceDialectEng {
		return text
	}
	if int(d) < len(tables) {
		return tables[d][text]
	}
	return ""
}

// PseudoKeywordSpelling returns this dialect's spelling of the pseudokeyword with the given English name,
// such as "dest" for "target".
func (d SourceDialect) PseudoKeywordSpelling(name string) string {
	if d == SourceDialectNone || d == SourceDialectEng {
		return name
	}
	if int(d) < len(dialectTextToPseudoKeyword) {
		for text, n := range dialectTextToPseudoKeyword[d] {
			if n == name {
				return text
			}
		}
	}
	return name
}

// PseudoKeywordSpellings returns the spellings of the pseudokeyword with the given English name in all
// dialects, without duplicates.
func PseudoKeywordSpellings(name string) []string {
	var spellings []string
	for dialect := range sourceDialectSuffixes {
		if spelling := SourceDialect(dialect).PseudoKeywordSpelling(name); !slices.Contains(spellings, spelling) {
			spellings = append(spellings, spelling)
		}
	}
	return spellings
}
