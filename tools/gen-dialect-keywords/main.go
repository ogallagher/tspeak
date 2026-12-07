// Command gen-dialect-keywords reads the keyword and pseudokeyword tables of a v8-speak checkout and writes
// the scanner's dialect keyword tables, dialectkeywords_generated.go, into the scanner package directory.
//
// Usage: gen-dialect-keywords [-check] -v8-speak <path> <scanner dir>
//
// With -check, it writes nothing and fails if the committed file differs from what it would write.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const outputFileName = "dialectkeywords_generated.go"

// englishSuffix is the v8-speak file suffix of English, which tspeak's textToKeyword covers. The other
// dialects are lined up against it.
const englishSuffix = "eng"

// dialect is a non-English dialect that both v8-speak and tspeak support.
type dialect struct {
	suffix   string // v8-speak file suffix, as in keywords-spa.txt
	constant string // core.SourceDialect constant
}

// dialects lists the dialects to generate. v8-speak can have tables for a dialect that it doesn't support yet;
// add one here when core.SourceDialect has it.
var dialects = []dialect{
	{suffix: "spa", constant: "SourceDialectSpa"},
}

// v8TokenKinds maps v8-speak's Token::X names to ast.Kind names. Token::FUTURE_STRICT_RESERVED_WORD
// stands for several keywords, so futureStrictReservedWordKinds maps those by English spelling.
var v8TokenKinds = map[string]string{
	"ASYNC":                       "KindAsyncKeyword",
	"AWAIT":                       "KindAwaitKeyword",
	"BREAK":                       "KindBreakKeyword",
	"CASE":                        "KindCaseKeyword",
	"CATCH":                       "KindCatchKeyword",
	"CLASS":                       "KindClassKeyword",
	"CONST":                       "KindConstKeyword",
	"CONTINUE":                    "KindContinueKeyword",
	"DEBUGGER":                    "KindDebuggerKeyword",
	"DEFAULT":                     "KindDefaultKeyword",
	"DELETE":                      "KindDeleteKeyword",
	"DO":                          "KindDoKeyword",
	"ELSE":                        "KindElseKeyword",
	"ENUM":                        "KindEnumKeyword",
	"EXPORT":                      "KindExportKeyword",
	"EXTENDS":                     "KindExtendsKeyword",
	"FALSE_LITERAL":               "KindFalseKeyword",
	"FINALLY":                     "KindFinallyKeyword",
	"FOR":                         "KindForKeyword",
	"FUNCTION":                    "KindFunctionKeyword",
	"FUTURE_STRICT_RESERVED_WORD": "",
	"GET":                         "KindGetKeyword",
	"IF":                          "KindIfKeyword",
	"IMPORT":                      "KindImportKeyword",
	"IN":                          "KindInKeyword",
	"INSTANCEOF":                  "KindInstanceOfKeyword",
	"LET":                         "KindLetKeyword",
	"NEW":                         "KindNewKeyword",
	"NULL_LITERAL":                "KindNullKeyword",
	"RETURN":                      "KindReturnKeyword",
	"SET":                         "KindSetKeyword",
	"STATIC":                      "KindStaticKeyword",
	"SUPER":                       "KindSuperKeyword",
	"SWITCH":                      "KindSwitchKeyword",
	"THIS":                        "KindThisKeyword",
	"THROW":                       "KindThrowKeyword",
	"TRUE_LITERAL":                "KindTrueKeyword",
	"TRY":                         "KindTryKeyword",
	"TYPEOF":                      "KindTypeOfKeyword",
	"VAR":                         "KindVarKeyword",
	"VOID":                        "KindVoidKeyword",
	"WHILE":                       "KindWhileKeyword",
	"WITH":                        "KindWithKeyword",
	"YIELD":                       "KindYieldKeyword",
}

const futureStrictReservedWord = "FUTURE_STRICT_RESERVED_WORD"

var futureStrictReservedWordKinds = map[string]string{
	"implements": "KindImplementsKeyword",
	"interface":  "KindInterfaceKeyword",
	"package":    "KindPackageKeyword",
	"private":    "KindPrivateKeyword",
	"protected":  "KindProtectedKeyword",
	"public":     "KindPublicKeyword",
}

// pseudoKeyword is what tspeak scans a v8-speak pseudokeyword as: a keyword of the given kind, or an
// identifier with the given English name.
type pseudoKeyword struct {
	kind string
	name string
}

// v8PseudoKeywords maps v8-speak's PseudoKeywordName::kX names to what tspeak scans them as.
var v8PseudoKeywords = map[string]pseudoKeyword{
	"kArguments":   {name: "arguments"},
	"kAs":          {kind: "KindAsKeyword"},
	"kConstructor": {kind: "KindConstructorKeyword"},
	"kEval":        {name: "eval"},
	"kFrom":        {kind: "KindFromKeyword"},
	"kMeta":        {name: "meta"},
	"kOf":          {kind: "KindOfKeyword"},
	"kProto":       {name: "__proto__"},
	"kTarget":      {name: "target"},
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("gen-dialect-keywords", flag.ContinueOnError)
	check := flags.Bool("check", false, "write nothing, and fail if the committed tables are out of date")
	v8Speak := flags.String("v8-speak", os.Getenv("V8_SPEAK"), "path to a v8-speak checkout (default $V8_SPEAK)")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: gen-dialect-keywords [-check] -v8-speak <path> <scanner dir>")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 || *v8Speak == "" {
		flags.Usage()
		return 2
	}
	scannerDir := flags.Arg(0)
	output, err := generate(*v8Speak, filepath.Join(scannerDir, "scanner.go"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen-dialect-keywords:", err)
		return 1
	}
	outputPath := filepath.Join(scannerDir, outputFileName)
	if *check {
		committed, err := os.ReadFile(outputPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen-dialect-keywords:", err)
			return 1
		}
		if !bytes.Equal(bytes.ReplaceAll(committed, []byte("\r\n"), []byte("\n")), output) {
			fmt.Fprintf(os.Stderr, "gen-dialect-keywords: %s does not match the tables in %s; run `npx hereby generate:dialect-keywords`\n", outputPath, *v8Speak)
			return 1
		}
		return 0
	}
	if err := os.WriteFile(outputPath, output, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen-dialect-keywords:", err)
		return 1
	}
	return 0
}

// entry is one `word, Prefix::Name` line of a v8-speak table.
type entry struct {
	word string
	name string
	line int
}

// dialectTables holds what one dialect's spellings scan as.
type dialectTables struct {
	dialect     dialect
	keywords    []wordKind // keywords, and pseudokeywords that tspeak scans as keywords
	identifiers []wordName // pseudokeywords that tspeak scans as identifiers
}

type wordKind struct{ word, kind string }

type wordName struct{ word, name string }

// generate reads and checks the v8-speak tables, and returns the formatted Go source of the dialect tables.
func generate(v8Speak string, scannerPath string) ([]byte, error) {
	englishKinds, err := readTextToKeyword(scannerPath)
	if err != nil {
		return nil, err
	}
	keywordsDir := filepath.Join(v8Speak, "src", "parsing", "keywords")
	pseudoKeywordsDir := filepath.Join(v8Speak, "src", "parsing", "pseudokeywords")
	if _, err = os.Stat(keywordsDir); err != nil {
		return nil, fmt.Errorf("not a v8-speak checkout (no src/parsing/keywords): %s", v8Speak)
	}

	readKeywords := func(suffix string) ([]entry, error) {
		return readEntries(filepath.Join(keywordsDir, "keywords-"+suffix+".txt"), "Token")
	}
	readPseudoKeywords := func(suffix string) ([]entry, error) {
		return readEntries(filepath.Join(pseudoKeywordsDir, "pseudokeywords-"+suffix+".txt"), "PseudoKeywordName")
	}

	englishKeywords, err := readKeywords(englishSuffix)
	if err != nil {
		return nil, err
	}
	englishPseudoKeywords, err := readPseudoKeywords(englishSuffix)
	if err != nil {
		return nil, err
	}
	keywordKinds, err := checkEnglishKeywords(englishKeywords, englishKinds)
	if err != nil {
		return nil, err
	}
	pseudoKeywords, err := checkEnglishPseudoKeywords(englishPseudoKeywords, englishKinds)
	if err != nil {
		return nil, err
	}

	// A translated word must not be an English keyword or pseudokeyword, in v8-speak or in tspeak.
	englishWords := make(map[string]bool, len(englishKinds))
	for word := range englishKinds {
		englishWords[word] = true
	}
	for _, e := range englishKeywords {
		englishWords[e.word] = true
	}
	for _, e := range englishPseudoKeywords {
		englishWords[e.word] = true
	}

	var tables []dialectTables
	for _, d := range dialects {
		keywords, err := readKeywords(d.suffix)
		if err != nil {
			return nil, err
		}
		pseudoKeywordEntries, err := readPseudoKeywords(d.suffix)
		if err != nil {
			return nil, err
		}
		t, err := buildDialectTables(d, englishKeywords, keywordKinds, keywords, englishPseudoKeywords, pseudoKeywords, pseudoKeywordEntries, englishWords)
		if err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return render(tables)
}

// readEntries reads the `word, <prefix>::Name` lines of a v8-speak table, skipping a gperf header that ends
// with `%%`, blank lines and `#` comments.
func readEntries(path string, prefix string) ([]entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	first := 0
	for i, line := range lines {
		if strings.TrimSpace(line) == "%%" {
			first = i + 1
			break
		}
	}
	var entries []entry
	words := make(map[string]int)
	names := make(map[string]int)
	for i := first; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lineNumber := i + 1
		word, value, ok := strings.Cut(line, ",")
		word, value = strings.TrimSpace(word), strings.TrimSpace(value)
		name, hasPrefix := strings.CutPrefix(value, prefix+"::")
		if !ok || !hasPrefix || name == "" || !isIdentifier(word) {
			return nil, fmt.Errorf("%s:%d: expected `<identifier>, %s::<name>`, got %q", path, lineNumber, prefix, line)
		}
		if previous, ok := words[word]; ok {
			return nil, fmt.Errorf("%s:%d: %q is already on line %d", path, lineNumber, word, previous)
		}
		words[word] = lineNumber
		if prefix != "Token" {
			// Several keywords share Token::FUTURE_STRICT_RESERVED_WORD, but pseudokeyword names are unique.
			if previous, ok := names[name]; ok {
				return nil, fmt.Errorf("%s:%d: %s::%s is already on line %d", path, lineNumber, prefix, name, previous)
			}
			names[name] = lineNumber
		}
		entries = append(entries, entry{word: word, name: name, line: lineNumber})
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("%s: no entries", path)
	}
	return entries, nil
}

// isIdentifier reports whether word can be scanned as one identifier. It is stricter than ECMAScript's
// ID_Start and ID_Continue, which is enough for keyword spellings.
func isIdentifier(word string) bool {
	for i, ch := range word {
		ok := ch == '_' || ch == '$' || unicode.IsLetter(ch)
		if i > 0 {
			ok = ok || unicode.IsDigit(ch) || unicode.In(ch, unicode.Mn, unicode.Mc)
		}
		if !ok {
			return false
		}
	}
	return word != "" && utf8.ValidString(word)
}

// checkEnglishKeywords maps each English keyword to its ast.Kind name, and checks it against tspeak's
// textToKeyword.
func checkEnglishKeywords(entries []entry, englishKinds map[string]string) ([]string, error) {
	kinds := make([]string, len(entries))
	used := make(map[string]bool)
	for i, e := range entries {
		kind, ok := v8TokenKinds[e.name]
		if !ok {
			return nil, fmt.Errorf("keywords-%s.txt:%d: unknown Token::%s; map it in v8TokenKinds", englishSuffix, e.line, e.name)
		}
		used[e.name] = true
		if e.name == futureStrictReservedWord {
			kind, ok = futureStrictReservedWordKinds[e.word]
			if !ok {
				return nil, fmt.Errorf("keywords-%s.txt:%d: unknown Token::%s %q; map it in futureStrictReservedWordKinds", englishSuffix, e.line, e.name, e.word)
			}
		}
		if englishKind := englishKinds[e.word]; englishKind != kind {
			return nil, fmt.Errorf("keywords-%s.txt:%d: Token::%s maps to %s, but textToKeyword maps %q to %q", englishSuffix, e.line, e.name, kind, e.word, englishKind)
		}
		kinds[i] = kind
	}
	for name := range v8TokenKinds {
		if !used[name] {
			return nil, fmt.Errorf("keywords-%s.txt has no Token::%s; remove it from v8TokenKinds", englishSuffix, name)
		}
	}
	return kinds, nil
}

// checkEnglishPseudoKeywords maps each English pseudokeyword to what tspeak scans it as, and checks it
// against tspeak's textToKeyword.
func checkEnglishPseudoKeywords(entries []entry, englishKinds map[string]string) ([]pseudoKeyword, error) {
	result := make([]pseudoKeyword, len(entries))
	for i, e := range entries {
		p, ok := v8PseudoKeywords[e.name]
		if !ok {
			return nil, fmt.Errorf("pseudokeywords-%s.txt:%d: unknown PseudoKeywordName::%s; map it in v8PseudoKeywords", englishSuffix, e.line, e.name)
		}
		englishKind := englishKinds[e.word]
		switch {
		case p.kind != "" && englishKind != p.kind:
			return nil, fmt.Errorf("pseudokeywords-%s.txt:%d: PseudoKeywordName::%s maps to %s, but textToKeyword maps %q to %q", englishSuffix, e.line, e.name, p.kind, e.word, englishKind)
		case p.kind == "" && englishKind != "":
			return nil, fmt.Errorf("pseudokeywords-%s.txt:%d: PseudoKeywordName::%s maps to an identifier, but textToKeyword maps %q to %s", englishSuffix, e.line, e.name, e.word, englishKind)
		case p.kind == "" && p.name != e.word:
			return nil, fmt.Errorf("pseudokeywords-%s.txt:%d: PseudoKeywordName::%s maps to the identifier %q, but its English spelling is %q", englishSuffix, e.line, e.name, p.name, e.word)
		}
		result[i] = p
	}
	for name := range v8PseudoKeywords {
		if !slices.ContainsFunc(entries, func(e entry) bool { return e.name == name }) {
			return nil, fmt.Errorf("pseudokeywords-%s.txt has no PseudoKeywordName::%s; remove it from v8PseudoKeywords", englishSuffix, name)
		}
	}
	return result, nil
}

// buildDialectTables lines a dialect's tables up with the English ones, as vscode-jspeak's gen-spa.ts does:
// keywords line by line, since several share a token, and pseudokeywords in the same order. It also checks
// that no translated word is an English keyword, and that no word has two meanings in the dialect.
func buildDialectTables(
	d dialect,
	englishKeywords []entry,
	keywordKinds []string,
	keywords []entry,
	englishPseudoKeywords []entry,
	pseudoKeywords []pseudoKeyword,
	pseudoKeywordEntries []entry,
	englishWords map[string]bool,
) (dialectTables, error) {
	t := dialectTables{dialect: d}
	keywordFile := "keywords-" + d.suffix + ".txt"
	pseudoKeywordFile := "pseudokeywords-" + d.suffix + ".txt"
	if len(keywords) != len(englishKeywords) {
		return t, fmt.Errorf("%s has %d keywords, but keywords-%s.txt has %d", keywordFile, len(keywords), englishSuffix, len(englishKeywords))
	}
	if len(pseudoKeywordEntries) != len(englishPseudoKeywords) {
		return t, fmt.Errorf("%s has %d pseudokeywords, but pseudokeywords-%s.txt has %d", pseudoKeywordFile, len(pseudoKeywordEntries), englishSuffix, len(englishPseudoKeywords))
	}

	meanings := make(map[string]string)
	add := func(file string, e entry, english entry, meaning string) error {
		if e.word != english.word && englishWords[e.word] {
			return fmt.Errorf("%s:%d: %s word %q (for %q) collides with an English keyword", file, e.line, d.suffix, e.word, english.word)
		}
		if previous, ok := meanings[e.word]; ok {
			return fmt.Errorf("%s:%d: %s word %q means both %s and %s", file, e.line, d.suffix, e.word, previous, meaning)
		}
		meanings[e.word] = meaning
		return nil
	}

	for i, e := range keywords {
		english := englishKeywords[i]
		if e.name != english.name {
			return t, fmt.Errorf("%s:%d: Token::%s (%q) does not line up with Token::%s (%q) in keywords-%s.txt", keywordFile, e.line, e.name, e.word, english.name, english.word, englishSuffix)
		}
		if err := add(keywordFile, e, english, keywordKinds[i]); err != nil {
			return t, err
		}
		t.keywords = append(t.keywords, wordKind{e.word, keywordKinds[i]})
	}
	for i, e := range pseudoKeywordEntries {
		english := englishPseudoKeywords[i]
		if e.name != english.name {
			return t, fmt.Errorf("%s:%d: PseudoKeywordName::%s (%q) does not line up with PseudoKeywordName::%s (%q) in pseudokeywords-%s.txt", pseudoKeywordFile, e.line, e.name, e.word, english.name, english.word, englishSuffix)
		}
		p := pseudoKeywords[i]
		if p.kind != "" {
			if err := add(pseudoKeywordFile, e, english, p.kind); err != nil {
				return t, err
			}
			t.keywords = append(t.keywords, wordKind{e.word, p.kind})
		} else {
			if err := add(pseudoKeywordFile, e, english, "identifier "+p.name); err != nil {
				return t, err
			}
			t.identifiers = append(t.identifiers, wordName{e.word, p.name})
		}
	}
	return t, nil
}

// readTextToKeyword returns the entries of the textToKeyword map literal in scanner.go, as English
// spelling to ast.Kind name.
func readTextToKeyword(scannerPath string) (map[string]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), scannerPath, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok || len(value.Names) != 1 || value.Names[0].Name != "textToKeyword" || len(value.Values) != 1 {
				continue
			}
			literal, ok := value.Values[0].(*ast.CompositeLit)
			if !ok {
				return nil, fmt.Errorf("%s: textToKeyword is not a map literal", scannerPath)
			}
			kinds := make(map[string]string, len(literal.Elts))
			for _, elt := range literal.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					return nil, fmt.Errorf("%s: unexpected textToKeyword element", scannerPath)
				}
				key, ok := kv.Key.(*ast.BasicLit)
				sel, ok2 := kv.Value.(*ast.SelectorExpr)
				if !ok || !ok2 || key.Kind != token.STRING {
					return nil, fmt.Errorf("%s: expected `\"text\": ast.Kind...` in textToKeyword", scannerPath)
				}
				text, err := strconv.Unquote(key.Value)
				if err != nil {
					return nil, err
				}
				kinds[text] = sel.Sel.Name
			}
			return kinds, nil
		}
	}
	return nil, errors.New(scannerPath + ": no textToKeyword")
}

func render(tables []dialectTables) ([]byte, error) {
	var b strings.Builder
	b.WriteString("// Code generated by tools/gen-dialect-keywords from v8-speak src/parsing/{keywords,pseudokeywords}/*.txt. DO NOT EDIT.\n\n")
	b.WriteString("package scanner\n\n")
	b.WriteString("import (\n\t\"github.com/microsoft/TypeScript/tsc/internal/ast\"\n\t\"github.com/microsoft/TypeScript/tsc/internal/core\"\n)\n\n")

	b.WriteString("// dialectTextToKeyword maps each non-English dialect's spellings of keywords, and of the pseudokeywords\n")
	b.WriteString("// that are keywords in textToKeyword, to their kinds. It is indexed by core.SourceDialect.\n")
	b.WriteString("var dialectTextToKeyword = [...]map[string]ast.Kind{\n")
	for _, t := range tables {
		fmt.Fprintf(&b, "\tcore.%s: {\n", t.dialect.constant)
		for _, k := range t.keywords {
			fmt.Fprintf(&b, "\t\t%s: ast.%s,\n", strconv.Quote(k.word), k.kind)
		}
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n\n")

	b.WriteString("// dialectTextToIdentifierName maps each non-English dialect's spellings of the pseudokeywords that are\n")
	b.WriteString("// identifiers, such as `arguments` and `meta`, to their English names. It is indexed by core.SourceDialect.\n")
	b.WriteString("var dialectTextToIdentifierName = [...]map[string]string{\n")
	for _, t := range tables {
		fmt.Fprintf(&b, "\tcore.%s: {\n", t.dialect.constant)
		for _, n := range t.identifiers {
			fmt.Fprintf(&b, "\t\t%s: %s,\n", strconv.Quote(n.word), strconv.Quote(n.name))
		}
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n")

	return format.Source([]byte(b.String()))
}
