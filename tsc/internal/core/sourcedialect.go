package core

import "strings"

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
