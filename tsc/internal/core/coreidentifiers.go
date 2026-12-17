package core

import (
	"iter"
	"strings"
)

// CoreIdentifierCategory says where a core identifier is core regardless of the object it is used on. A core
// identifier without a category is core only on objects that have it as a builtin property.
type CoreIdentifierCategory uint8

const (
	// CoreIdentifierCategoryGlobal is for properties of the global object.
	CoreIdentifierCategoryGlobal CoreIdentifierCategory = 1 << iota
	// CoreIdentifierCategoryProtocol is for names of language protocols, such as `then`, which are core on
	// every object.
	CoreIdentifierCategoryProtocol
	// CoreIdentifierCategoryObjectPrototype is for properties of Object.prototype.
	CoreIdentifierCategoryObjectPrototype
	// CoreIdentifierCategoryFunction is for properties of functions.
	CoreIdentifierCategoryFunction
	// CoreIdentifierCategoryModule is for module export names that the language defines.
	CoreIdentifierCategoryModule
	// CoreIdentifierCategoryWrapperParameter is for parameters of the function that an embedder wraps around
	// a file, such as `require`. Only embedders' identifiers have it.
	CoreIdentifierCategoryWrapperParameter

	CoreIdentifierCategoryNone CoreIdentifierCategory = 0
)

// customNamePrefix starts the symbol name of a custom name. It is a noncharacter, so no identifier has it.
// v8-speak prefixes the property key in the same way.
const customNamePrefix = "\uFDD0"

// CustomName returns the symbol name of text used as a custom name: the canonical name of a core identifier,
// in a place where it would be core, in a dialect that spells that identifier differently. For example,
// `parseInt` in js-spa is a custom global, not the builtin, which js-spa spells `materializaEnt`.
func CustomName(text string) string {
	return customNamePrefix + text
}

// WithoutCustomNamePrefix returns the text in source code of a symbol name that may be a custom name.
func WithoutCustomNamePrefix(name string) string {
	return strings.TrimPrefix(name, customNamePrefix)
}

// CoreIdentifiers is a vocabulary of core identifiers: the names that a JavaScript engine or its embedder
// defines, which each dialect spells in its own way. Canonical names are the English ones. See "Core
// identifiers" in v8-speak's README.
type CoreIdentifiers struct {
	// categories has the canonical names that have a category.
	categories map[string]CoreIdentifierCategory
	// textToName and nameToText map spellings to canonical names and back, for every identifier. They are
	// indexed by SourceDialect, and have no entries for English.
	textToName []map[string]string
	nameToText []map[string]string
}

// BuiltinCoreIdentifiers returns the core identifiers of the engine itself, v8-speak.
func BuiltinCoreIdentifiers() *CoreIdentifiers {
	return builtinCoreIdentifiers()
}

// Name returns the canonical name of the core identifier that text spells in the given dialect, such as
// "parseInt" for "materializaEnt", or "" if it spells none. In English, every text is returned as is.
func (c *CoreIdentifiers) Name(dialect SourceDialect, text string) string {
	if dialect.IsEnglish() {
		return text
	}
	if dialect > 0 && int(dialect) < len(c.textToName) {
		return c.textToName[dialect][text]
	}
	return ""
}

// Spelling returns the given dialect's spelling of the core identifier with the given canonical name, or name
// itself if it is not a core identifier.
func (c *CoreIdentifiers) Spelling(dialect SourceDialect, name string) string {
	if dialect > 0 && int(dialect) < len(c.nameToText) {
		if text, ok := c.nameToText[dialect][name]; ok {
			return text
		}
	}
	return name
}

// IsRespelled reports whether text is the canonical name of a core identifier that the given dialect spells
// differently, so that it is a custom name where that identifier would be core.
func (c *CoreIdentifiers) IsRespelled(dialect SourceDialect, text string) bool {
	return c.Spelling(dialect, text) != text
}

// Names returns the canonical names that have any of the given categories, in no particular order.
func (c *CoreIdentifiers) Names(categories CoreIdentifierCategory) iter.Seq[string] {
	return func(yield func(string) bool) {
		for name, nameCategories := range c.categories {
			if nameCategories&categories != 0 && !yield(name) {
				return
			}
		}
	}
}

// Categories returns the categories of the core identifier with the given canonical name.
func (c *CoreIdentifiers) Categories(name string) CoreIdentifierCategory {
	return c.categories[name]
}

// SymbolName returns the symbol name of text, as written in the given dialect, in a place where the core
// identifiers of the given categories are core: the canonical name of such an identifier, a custom name, or
// else text.
func (c *CoreIdentifiers) SymbolName(dialect SourceDialect, text string, categories CoreIdentifierCategory) string {
	if dialect.IsEnglish() || categories == CoreIdentifierCategoryNone {
		return text
	}
	if name := c.Name(dialect, text); name != "" && c.categories[name]&categories != 0 {
		return name
	}
	if c.categories[text]&categories != 0 && c.IsRespelled(dialect, text) {
		return CustomName(text)
	}
	return text
}

// GlobalSymbolName returns the symbol name of the global that text means in this dialect: the canonical name of
// a builtin, a custom name, or else text.
func (d SourceDialect) GlobalSymbolName(text string) string {
	if d.IsEnglish() {
		return text
	}
	return BuiltinCoreIdentifiers().SymbolName(d, text, CoreIdentifierCategoryGlobal)
}

// GlobalText returns how this dialect writes the global with the given symbol name, the inverse of
// GlobalSymbolName.
func (d SourceDialect) GlobalText(symbolName string) string {
	if !d.IsEnglish() {
		if c := BuiltinCoreIdentifiers(); c.Categories(symbolName)&CoreIdentifierCategoryGlobal != 0 {
			return c.Spelling(d, symbolName)
		}
	}
	return WithoutCustomNamePrefix(symbolName)
}
