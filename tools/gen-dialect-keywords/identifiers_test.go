package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// testIdentifiers are the core identifier lists that writeV8Speak writes, by file name. They spell words like
// spell does, except that return, a keyword, has no spa entry.
var testIdentifiers = map[string][]string{
	"identifiers-eng.txt": {
		"# Core identifiers.", "",
		"# global", "Array, Array", "eval, eval", "",
		"# prototype", "length, length", "return, return", "constructor, constructor", "$1, $1",
	},
	"identifiers-spa.txt": {
		"# global", "Arreglo, Array", "eval, eval", "",
		"# prototype", "longitud, length", "constructor, constructor", "$1, $1",
	},
	"categories.txt": {"# protocol", "protocol, return", "object, constructor", "function, constructor", "function, length"},
}

// writeLists writes lists, with the changed ones replaced, into dir. A changed list that is nil is left out.
func writeLists(t *testing.T, dir string, lists map[string][]string, changed map[string][]string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, lines := range lists {
		path := filepath.Join(dir, name)
		if replacement, ok := changed[name]; ok {
			if replacement == nil {
				if err := os.RemoveAll(path); err != nil {
					t.Fatal(err)
				}
				continue
			}
			lines = replacement
		}
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// writeIdentifierV8Speak writes a v8-speak checkout whose identifier lists are testIdentifiers with the
// changed ones replaced.
func writeIdentifierV8Speak(t *testing.T, changed map[string][]string) string {
	t.Helper()
	engKeywords, engPseudoKeywords := englishTables(t)
	v8Speak := writeV8Speak(t, engKeywords, translate(engKeywords, spell), engPseudoKeywords, translate(engPseudoKeywords, spell))
	writeLists(t, filepath.Join(v8Speak, "src", "parsing", "identifiers"), testIdentifiers, changed)
	return v8Speak
}

// replaceLine returns a copy of lines with the line old replaced by replacement, or removed if it is empty.
func replaceLine(t *testing.T, lines []string, old string, replacement string) []string {
	t.Helper()
	i := slices.Index(lines, old)
	if i < 0 {
		t.Fatalf("no line %q", old)
	}
	if replacement == "" {
		return slices.Delete(slices.Clone(lines), i, i+1)
	}
	lines = slices.Clone(lines)
	lines[i] = replacement
	return lines
}

// checkGenerated checks that output, without the alignment that gofmt adds, contains each expected text.
func checkGenerated(t *testing.T, output []byte, expected []string) {
	t.Helper()
	if version, ok := readVersion(output); !ok || version != testVersion {
		t.Errorf("readVersion of the generated header: got %q, %v, expected %q", version, ok, testVersion)
	}
	generated := strings.Join(strings.Fields(string(output)), " ")
	for _, text := range expected {
		if !strings.Contains(generated, text) {
			t.Errorf("generated tables do not contain %q:\n%s", text, output)
		}
	}
}

func TestRenderIdentifiers(t *testing.T) {
	t.Parallel()
	identifiers, err := readIdentifiers(writeIdentifierV8Speak(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	output, err := renderIdentifiers(testVersion, identifiers)
	if err != nil {
		t.Fatal(err)
	}
	checkGenerated(t, output, []string{
		"var builtinCoreIdentifiers = sync.OnceValue(func() *CoreIdentifiers {",
		`categories: map[string]CoreIdentifierCategory{ "Array": CoreIdentifierCategoryGlobal, "eval": CoreIdentifierCategoryGlobal, "length": CoreIdentifierCategoryFunction, "return": CoreIdentifierCategoryProtocol, "constructor": CoreIdentifierCategoryObjectPrototype | CoreIdentifierCategoryFunction, }`,
		`textToName: []map[string]string{ SourceDialectSpa: { "Arreglo": "Array", "eval": "eval", "longitud": "length", "return_es": "return", "constructor": "constructor", "$1": "$1", }, }`,
		`nameToText: []map[string]string{ SourceDialectSpa: { "Array": "Arreglo", "eval": "eval", "length": "longitud", "return": "return_es", "constructor": "constructor", "$1": "$1", }, }`,
	})
}

// TestReadIdentifiersKeywordProperty checks that a keyword of the dialect can spell a name that is not a global,
// as `o.if` is a property in js-eng.
func TestReadIdentifiersKeywordProperty(t *testing.T) {
	t.Parallel()
	spa := testIdentifiers["identifiers-spa.txt"]
	identifiers, err := readIdentifiers(writeIdentifierV8Speak(t, map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "longitud, length", "if_es, length")}))
	if err != nil {
		t.Fatal(err)
	}
	if spelling := identifiers.spellings["spa"]["length"]; spelling != "if_es" {
		t.Errorf("spelling of length: got %q, expected %q", spelling, "if_es")
	}
}

func TestReadIdentifiersErrors(t *testing.T) {
	t.Parallel()
	eng, spa, categories := testIdentifiers["identifiers-eng.txt"], testIdentifiers["identifiers-spa.txt"], testIdentifiers["categories.txt"]
	long := strings.Repeat("á", maxSpellingLength/2) + "a"
	tests := []struct {
		name     string
		changed  map[string][]string
		expected string
	}{
		{"canonical entry with another spelling", map[string][]string{"identifiers-eng.txt": replaceLine(t, eng, "length, length", "longitud, length")}, "must repeat the name"},
		{"canonical name that is not ASCII", map[string][]string{"identifiers-eng.txt": replaceLine(t, eng, "length, length", "año, año")}, "is not an ASCII identifier"},
		{"duplicate canonical name", map[string][]string{"identifiers-eng.txt": replaceLine(t, eng, "length, length", "Array, Array")}, `"Array" is already on line`},
		{"missing entry", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "longitud, length", "")}, `expected an entry for "length"`},
		{"missing last entry", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "$1, $1", "")}, `no entry for "$1"`},
		{"entry for a keyword", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "constructor, constructor", "regresa, return")}, `expected an entry for "constructor", as in the order of identifiers-eng.txt, got "return"`},
		{"extra entry", map[string][]string{"identifiers-spa.txt": append(slices.Clone(spa), "nombre, name")}, `unexpected entry for "name"`},
		{"entry without a comma", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "longitud, length", "longitud")}, "expected two names separated by a comma"},
		{"not an identifier", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "longitud, length", "lon-gitud, length")}, "is not an identifier"},
		{"too long in UTF-8", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "longitud, length", long+", length")}, "is longer than 64 bytes"},
		{"word with two meanings", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "longitud, length", "Arreglo, length")}, `"Arreglo" spells both "Array" and "length"`},
		{"canonical name of another identifier", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "longitud, length", "Array, length")}, "is the canonical name of another core identifier"},
		{"keyword of the dialect for a global", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "Arreglo, Array", "if_es, Array")}, `"if_es" (for "Array") is a keyword in spa, which can only spell a property`},
		{"differs from the pseudokeyword", map[string][]string{"identifiers-spa.txt": replaceLine(t, spa, "eval, eval", "evalúa, eval")}, "must match the pseudokeyword spelling"},
		{"unknown category", map[string][]string{"categories.txt": append(slices.Clone(categories), "global, Array")}, `unknown category "global"`},
		{"category of an unknown name", map[string][]string{"categories.txt": append(slices.Clone(categories), "protocol, then")}, `"then" is not a canonical name`},
		{"duplicate category", map[string][]string{"categories.txt": append(slices.Clone(categories), "protocol, return")}, "duplicate `protocol, return`"},
		{"missing list", map[string][]string{"identifiers-spa.txt": nil}, "identifiers-spa.txt"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			_, err := readIdentifiers(writeIdentifierV8Speak(t, test.changed))
			if err == nil || !strings.Contains(err.Error(), test.expected) {
				t.Errorf("got error %v, expected one containing %q", err, test.expected)
			}
		})
	}
}
