package checker

import (
	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/scanner"
)

// initializeGlobalCollisions finds the builtin globals that a value declared in another dialect collides with.
// v8-speak throws when a script reads or writes a builtin global while the global object also has a property
// that another dialect defined and that is spelled like the builtin in the script's dialect.
func (c *Checker) initializeGlobalCollisions() {
	if !c.hasDialects {
		return
	}
	builtins := core.BuiltinCoreIdentifiers()
	add := func(dialect core.SourceDialect, name string, collidingName string) {
		if symbol := c.getSymbol(c.globals, collidingName, ast.SymbolFlagsValue); symbol != nil {
			if c.globalCollisions == nil {
				c.globalCollisions = make(map[globalInDialect]*ast.Symbol)
			}
			c.globalCollisions[globalInDialect{dialect, name}] = symbol
		}
	}
	for name := range builtins.Names(core.CoreIdentifierCategoryGlobal) {
		if name == c.undefinedSymbol.Name() {
			// v8 reads it as a constant, without looking at the global object.
			continue
		}
		for dialect := core.SourceDialectNone; dialect.IsValid(); dialect++ {
			if text := builtins.Spelling(dialect, name); text == name {
				// Another dialect spells this name differently, and uses it for a global of its own.
				add(dialect, name, core.CustomName(name))
			} else {
				// This dialect's spelling is an ordinary name elsewhere.
				add(dialect, name, text)
			}
		}
	}
}

// globalInDialect is a builtin global, by canonical name, as code in a dialect refers to it.
type globalInDialect struct {
	dialect core.SourceDialect
	name    string
}

// checkGlobalCollision reports a reference to a builtin global that another dialect's global collides with.
func (c *Checker) checkGlobalCollision(errorLocation *ast.Node, result *ast.Symbol, meaning ast.SymbolFlags) {
	// Only values exist at run time.
	if len(c.globalCollisions) == 0 || errorLocation == nil || meaning&ast.SymbolFlagsValue != ast.SymbolFlagsValue || IsInTypeQuery(errorLocation) {
		return
	}
	// Most references are to locals, so check for a builtin before looking for the source file.
	name := result.Name()
	if core.BuiltinCoreIdentifiers().Categories(name)&core.CoreIdentifierCategoryGlobal == 0 || c.globals.Get(name) != result {
		return
	}
	dialect := ast.GetSourceFileOfNode(errorLocation).SourceDialect
	collision := c.globalCollisions[globalInDialect{dialect, name}]
	if collision == nil {
		return
	}
	text := dialect.GlobalText(name)
	diagnostic := c.error(errorLocation, diagnostics.The_builtin_global_0_collides_with_a_global_0_declared_in_another_dialect, text)
	if collision.ValueDeclaration() != nil {
		diagnostic.AddRelatedInfo(createDiagnosticForNode(core.OrElse(ast.GetNameOfDeclaration(collision.ValueDeclaration()), collision.ValueDeclaration()), diagnostics.X_0_is_declared_here, text))
	}
}

// getGlobalName is ast.GetGlobalName, without its search for the source file if all files are in English.
func (c *Checker) getGlobalName(node *ast.Node) string {
	if !c.hasDialects {
		return node.Text()
	}
	return ast.GetGlobalName(node)
}

// getGlobalText returns how the dialect at location writes the name of symbol, if it is a global, or else name.
func (c *Checker) getGlobalText(location *ast.Node, symbol *ast.Symbol, name string) string {
	if file := ast.GetSourceFileOfNode(location); file != nil && !file.SourceDialect.IsEnglish() && c.globals.Get(symbol.Name()) == symbol {
		return file.SourceDialect.GlobalText(symbol.Name())
	}
	return name
}

// getSuggestedGlobal is the name resolver's LookupGlobal for spelling suggestions: it compares name with the
// globals as the dialect writes them.
func (c *Checker) getSuggestedGlobal(dialect core.SourceDialect, name string, meaning ast.SymbolFlags) *ast.Symbol {
	if symbol := c.getSymbol(c.globals, dialect.GlobalSymbolName(name), meaning); symbol != nil {
		return symbol
	}
	// The English name of a builtin stands for the dialect's spelling.
	if dialect.GlobalText(name) != name {
		if symbol := c.getSymbol(c.globals, name, meaning); symbol != nil {
			return symbol
		}
	}
	return c.getSpellingSuggestion(name, core.ConcatenateSeq(c.globals.Values(), getPrimitiveTypeAliasSuggestions(c.globals)), meaning, func(candidate *ast.Symbol) string {
		text := dialect.GlobalText(candidate.Name())
		if dialect.GlobalSymbolName(text) != candidate.Name() {
			// Another dialect declares it, and this one cannot refer to it.
			return ""
		}
		return text
	})
}

// getPropertyKey returns the key that a property name written as text at node means, where the core identifiers
// of the given categories are core. See ast.GetPropertyKeyName.
func (c *Checker) getPropertyKey(node *ast.Node, text string, categories core.CoreIdentifierCategory) string {
	if !c.hasDialects {
		return text
	}
	return ast.GetPropertyKeyName(node, text, categories)
}

// getKeyOfPropertyNameNode returns the key of a property name as written, if the name is known when parsing:
// an identifier, a string literal, or a computed name of a string literal. Other names are returned as text.
func (c *Checker) getKeyOfPropertyNameNode(name *ast.Node, text string, categories core.CoreIdentifierCategory) string {
	if !c.hasDialects {
		return text
	}
	expression := name
	if ast.IsComputedPropertyName(name) {
		expression = name.Expression()
	}
	if ast.IsIdentifier(expression) && expression == name || ast.IsStringLiteralLike(expression) {
		return ast.GetPropertyKeyName(name, text, categories)
	}
	return text
}

// getAccessKeyCategories returns the categories of core identifiers that are core for the name in a member
// access on leftType, before the receiver is known: language protocol names, and on the namespace object of a
// module also `default`.
func (c *Checker) getAccessKeyCategories(leftType *Type) core.CoreIdentifierCategory {
	if leftType.symbol != nil && IsExternalModuleSymbol(leftType.symbol) {
		return core.CoreIdentifierCategoriesModuleExport
	}
	return core.CoreIdentifierCategoryProtocol
}

// getKeyOfIndex returns the key of a property name that is known when parsing, written as the index of an access:
// a string literal in an element access or an indexed access type, which converts language protocol names, or
// a property name in a destructuring pattern, which converts them as an object literal does.
func (c *Checker) getKeyOfIndex(name string, accessNode *ast.Node) string {
	if !c.hasDialects || accessNode == nil {
		return name
	}
	switch {
	case ast.IsElementAccessExpression(accessNode):
		if argument := accessNode.AsElementAccessExpression().ArgumentExpression; ast.IsStringLiteralLike(argument) {
			return ast.GetPropertyKeyName(argument, name, core.CoreIdentifierCategoryProtocol)
		}
	case ast.IsIndexedAccessTypeNode(accessNode):
		if index := accessNode.AsIndexedAccessTypeNode().IndexType; ast.IsLiteralTypeNode(index) && ast.IsStringLiteralLike(index.AsLiteralTypeNode().Literal) {
			return ast.GetPropertyKeyName(index, name, core.CoreIdentifierCategoryProtocol)
		}
	case ast.IsPropertyName(accessNode) && accessNode.Parent != nil && ast.IsBindingElement(accessNode.Parent):
		return c.getKeyOfPropertyNameNode(accessNode, name, core.CoreIdentifierCategoriesLiteralKey)
	}
	return name
}

// getExportKeyCategoriesOfSymbol returns the categories of core identifiers that are core for the names of the
// exports of symbol, as the binder declares them: a module's export names, or the keys of a namespace, an enum,
// a class or a function.
func getExportKeyCategoriesOfSymbol(symbol *ast.Symbol) core.CoreIdentifierCategory {
	switch {
	case IsExternalModuleSymbol(symbol):
		return core.CoreIdentifierCategoriesModuleExport
	case symbol.Flags()&(ast.SymbolFlagsClass|ast.SymbolFlagsFunction) != 0:
		return core.CoreIdentifierCategoriesLiteralKey | core.CoreIdentifierCategoryFunction
	}
	return core.CoreIdentifierCategoriesLiteralKey
}

// getKeyTypeOfInOperand returns the type of the key that the left operand of `in` names: a string literal is a
// constant key, which converts language protocol names. Other operands are keys at run time.
func (c *Checker) getKeyTypeOfInOperand(left *ast.Node, leftType *Type) *Type {
	if !c.hasDialects || !ast.IsStringLiteralLike(left) || leftType.flags&TypeFlagsStringLiteral == 0 {
		return leftType
	}
	text := getPropertyNameFromType(leftType)
	if key := ast.GetPropertyKeyName(left, text, core.CoreIdentifierCategoryProtocol); key != text {
		return c.getStringLiteralType(key)
	}
	return leftType
}

// declarationNameText returns the name of a declaration as written.
func declarationNameText(declaration *ast.Node) string {
	return scanner.DeclarationNameToString(ast.GetNameOfDeclaration(declaration))
}
