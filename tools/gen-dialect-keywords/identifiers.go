package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	identifiersOutputFileName = "dialectidentifiers_generated.go"
	categoriesFileName        = "categories.txt"
	// globalSection is the comment that starts the list of globals in an English identifier list. Any other
	// comment line ends it.
	globalSection = "# global"
	// maxSpellingLength is v8-speak's limit on the UTF-8 length of a spelling, in bytes.
	maxSpellingLength = 64
)

// builtinCategories maps the categories of v8-speak's categories.txt to core.CoreIdentifierCategory constants.
// Globals come from the global section of the English list instead.
var builtinCategories = map[string]string{
	"protocol": "CoreIdentifierCategoryProtocol",
	"object":   "CoreIdentifierCategoryObjectPrototype",
	"function": "CoreIdentifierCategoryFunction",
	"module":   "CoreIdentifierCategoryModule",
}

const globalCategory = "CoreIdentifierCategoryGlobal"

// coreNamePseudoKeywords are the pseudokeywords that are also core names, so their two spellings must match.
// Others, such as `from` and `of`, are syntax, unrelated to the properties of the same name.
var coreNamePseudoKeywords = []string{"arguments", "assert", "constructor", "eval", "__proto__"}

// identifierTables holds v8-speak's core identifiers.
type identifierTables struct {
	names      []string                     // canonical names, in the order of the English list
	categories map[string][]string          // core.CoreIdentifierCategory constants by canonical name
	spellings  map[string]map[string]string // spelling by canonical name, by dialect suffix
}

func identifiersFileName(suffix string) string {
	return "identifiers-" + suffix + ".txt"
}

// dialectWords holds what the identifier checks need of a dialect's keyword and pseudokeyword tables.
type dialectWords struct {
	keywords       map[string]string // spelling by English keyword
	reserved       map[string]bool   // spellings of keywords
	pseudoKeywords map[string]string // spelling by English pseudokeyword
}

// readDialectWords lines a dialect's keyword and pseudokeyword tables up with the English ones. readTables
// reports tables that don't line up, so this only guards against them.
func readDialectWords(v8Speak string, suffix string) (*dialectWords, error) {
	read := func(dir string, prefix string) (map[string]string, error) {
		path := func(suffix string) string {
			return filepath.Join(v8Speak, "src", "parsing", dir, dir+"-"+suffix+".txt")
		}
		english, err := readEntries(path(englishSuffix), prefix)
		if err != nil {
			return nil, err
		}
		translated, err := readEntries(path(suffix), prefix)
		if err != nil {
			return nil, err
		}
		if len(english) != len(translated) {
			return nil, fmt.Errorf("%s has %d entries, but the English table has %d", path(suffix), len(translated), len(english))
		}
		spellings := make(map[string]string, len(english))
		for i, e := range english {
			spellings[e.word] = translated[i].word
		}
		return spellings, nil
	}
	keywords, err := read("keywords", keywordPrefix)
	if err != nil {
		return nil, err
	}
	pseudoKeywords, err := read("pseudokeywords", pseudoKeywordPrefix)
	if err != nil {
		return nil, err
	}
	words := &dialectWords{keywords: keywords, reserved: make(map[string]bool, len(keywords)), pseudoKeywords: pseudoKeywords}
	for _, spelling := range keywords {
		words.reserved[spelling] = true
	}
	return words, nil
}

// pair is one `first, second` line of an identifier list or of categories.txt.
type pair struct {
	first, second string
	line          int
	isGlobal      bool // in the global section
}

// readPairs reads the `first, second` lines of an identifier list or of categories.txt, skipping blank lines
// and `#` comments.
func readPairs(path string) ([]pair, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%s: not valid UTF-8", path)
	}
	var pairs []pair
	isGlobal := false
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			isGlobal = line == globalSection
			continue
		}
		if line == "" {
			continue
		}
		first, second, ok := strings.Cut(line, ",")
		first, second = strings.TrimSpace(first), strings.TrimSpace(second)
		if !ok || first == "" || second == "" {
			return nil, fmt.Errorf("%s:%d: expected two names separated by a comma, got %q", path, i+1, line)
		}
		pairs = append(pairs, pair{first, second, i + 1, isGlobal})
	}
	return pairs, nil
}

// readCanonicalNames reads an English identifier list, whose entries repeat the canonical name, and returns
// the names and those in its global section.
func readCanonicalNames(path string) (names []string, globals []string, err error) {
	pairs, err := readPairs(path)
	if err != nil {
		return nil, nil, err
	}
	seen := make(map[string]int, len(pairs))
	for _, p := range pairs {
		name := p.second
		if p.first != name {
			return nil, nil, fmt.Errorf("%s:%d: canonical entry `%s, %s` must repeat the name", path, p.line, p.first, name)
		}
		if !isIdentifier(name) || strings.ContainsFunc(name, func(ch rune) bool { return ch >= utf8.RuneSelf }) {
			return nil, nil, fmt.Errorf("%s:%d: %q is not an ASCII identifier", path, p.line, name)
		}
		if len(name) > maxSpellingLength {
			return nil, nil, fmt.Errorf("%s:%d: %q is longer than %d bytes", path, p.line, name, maxSpellingLength)
		}
		if previous, ok := seen[name]; ok {
			return nil, nil, fmt.Errorf("%s:%d: %q is already on line %d", path, p.line, name, previous)
		}
		seen[name] = p.line
		names = append(names, name)
		if p.isGlobal {
			globals = append(globals, name)
		}
	}
	return names, globals, nil
}

// readSpellings reads a dialect's identifier list, which has one `spelling, canonical` entry per canonical
// name that is not a js-eng keyword, in the order of the English list. It returns the spelling of every
// canonical name, and makes the same checks as v8-speak's gen-identifiers-gen-h.py. Code refers to the names in
// bindingNames without an object, so a keyword of the dialect cannot spell them; it can spell any other name,
// as `o.if` is a property in js-eng.
func readSpellings(path string, suffix string, names []string, bindingNames map[string]bool, words *dialectWords) (map[string]string, error) {
	pairs, err := readPairs(path)
	if err != nil {
		return nil, err
	}
	spellings := make(map[string]string, len(names))
	next := 0
	for _, name := range names {
		if keyword, ok := words.keywords[name]; ok {
			spellings[name] = keyword
			continue
		}
		if next == len(pairs) {
			return nil, fmt.Errorf("%s: no entry for %q", path, name)
		}
		p := pairs[next]
		if p.second != name {
			return nil, fmt.Errorf("%s:%d: expected an entry for %q, as in the order of %s, got %q", path, p.line, name, identifiersFileName(englishSuffix), p.second)
		}
		spellings[name] = p.first
		next++
	}
	if next < len(pairs) {
		return nil, fmt.Errorf("%s:%d: unexpected entry for %q", path, pairs[next].line, pairs[next].second)
	}

	for _, name := range coreNamePseudoKeywords {
		if spelling, ok := spellings[name]; ok && spelling != words.pseudoKeywords[name] {
			return nil, fmt.Errorf("%s: %q (for %q) must match the pseudokeyword spelling %q", path, spelling, name, words.pseudoKeywords[name])
		}
	}
	isName := make(map[string]bool, len(names))
	for _, name := range names {
		isName[name] = true
	}
	seen := make(map[string]string, len(names))
	for _, name := range names {
		spelling := spellings[name]
		_, isKeyword := words.keywords[name]
		switch previous, isDuplicate := seen[spelling]; {
		case !isIdentifier(spelling):
			return nil, fmt.Errorf("%s: %q (for %q) is not an identifier", path, spelling, name)
		case len(spelling) > maxSpellingLength:
			return nil, fmt.Errorf("%s: %q (for %q) is longer than %d bytes", path, spelling, name, maxSpellingLength)
		case isDuplicate:
			return nil, fmt.Errorf("%s: %q spells both %q and %q", path, spelling, previous, name)
		case spelling != name && isName[spelling]:
			return nil, fmt.Errorf("%s: %q (for %q) is the canonical name of another core identifier", path, spelling, name)
		case bindingNames[name] && !isKeyword && words.reserved[spelling]:
			return nil, fmt.Errorf("%s: %q (for %q) is a keyword in %s, which can only spell a property", path, spelling, name, suffix)
		}
		seen[spelling] = name
	}
	return spellings, nil
}

// addCategory gives name a category, and reports whether it did not have it yet.
func (t *identifierTables) addCategory(name string, category string) bool {
	if slices.Contains(t.categories[name], category) {
		return false
	}
	t.categories[name] = append(t.categories[name], category)
	return true
}

// readIdentifiers reads and checks v8-speak's core identifier lists.
func readIdentifiers(v8Speak string) (*identifierTables, error) {
	dir := filepath.Join(v8Speak, "src", "parsing", "identifiers")
	names, globals, err := readCanonicalNames(filepath.Join(dir, identifiersFileName(englishSuffix)))
	if err != nil {
		return nil, err
	}
	t := &identifierTables{names: names, categories: make(map[string][]string), spellings: make(map[string]map[string]string)}
	for _, name := range globals {
		t.addCategory(name, globalCategory)
	}
	categoriesPath := filepath.Join(dir, categoriesFileName)
	pairs, err := readPairs(categoriesPath)
	if err != nil {
		return nil, err
	}
	for _, p := range pairs {
		category, ok := builtinCategories[p.first]
		if !ok {
			return nil, fmt.Errorf("%s:%d: unknown category %q; map it in builtinCategories", categoriesPath, p.line, p.first)
		}
		if !slices.Contains(names, p.second) {
			return nil, fmt.Errorf("%s:%d: %q is not a canonical name", categoriesPath, p.line, p.second)
		}
		if !t.addCategory(p.second, category) {
			return nil, fmt.Errorf("%s:%d: duplicate `%s, %s`", categoriesPath, p.line, p.first, p.second)
		}
	}
	// Pseudokeywords also have a meaning without an object, as syntax.
	bindingNames := make(map[string]bool, len(globals)+len(coreNamePseudoKeywords))
	for _, name := range slices.Concat(globals, coreNamePseudoKeywords) {
		bindingNames[name] = true
	}
	for _, d := range dialects {
		words, err := readDialectWords(v8Speak, d.suffix)
		if err != nil {
			return nil, err
		}
		spellings, err := readSpellings(filepath.Join(dir, identifiersFileName(d.suffix)), d.suffix, names, bindingNames, words)
		if err != nil {
			return nil, err
		}
		t.spellings[d.suffix] = spellings
	}
	return t, nil
}

// renderIdentifiers returns the Go source of the core package's table of core identifiers.
func renderIdentifiers(version string, t *identifierTables) ([]byte, error) {
	var b strings.Builder
	b.WriteString(headerPrefix)
	b.WriteString(version)
	b.WriteString(headerSuffix)
	b.WriteString("\n\npackage core\n\nimport \"sync\"\n\n")
	b.WriteString("// builtinCoreIdentifiers are v8-speak's core identifiers: the names of builtin globals, properties and\n")
	b.WriteString("// protocols.\n")
	b.WriteString("var builtinCoreIdentifiers = sync.OnceValue(func() *CoreIdentifiers {\n\treturn &CoreIdentifiers{\n")

	b.WriteString("\t\tcategories: map[string]CoreIdentifierCategory{\n")
	for _, name := range t.names {
		if categories := t.categories[name]; len(categories) != 0 {
			fmt.Fprintf(&b, "\t\t\t%s: %s,\n", strconv.Quote(name), strings.Join(categories, " | "))
		}
	}
	b.WriteString("\t\t},\n")

	writeTable := func(field string, entry func(name string, spelling string) (string, string)) {
		fmt.Fprintf(&b, "\t\t%s: []map[string]string{\n", field)
		for _, d := range dialects {
			fmt.Fprintf(&b, "\t\t\t%s: {\n", d.constant)
			for _, name := range t.names {
				key, value := entry(name, t.spellings[d.suffix][name])
				fmt.Fprintf(&b, "\t\t\t\t%s: %s,\n", strconv.Quote(key), strconv.Quote(value))
			}
			b.WriteString("\t\t\t},\n")
		}
		b.WriteString("\t\t},\n")
	}
	writeTable("textToName", func(name, spelling string) (string, string) { return spelling, name })
	writeTable("nameToText", func(name, spelling string) (string, string) { return name, spelling })
	b.WriteString("\t}\n})\n")
	return format.Source([]byte(b.String()))
}
