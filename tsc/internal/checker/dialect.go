package checker

import (
	"slices"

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
	if isPropertyNameKnownWhenParsing(name) {
		return ast.GetPropertyKeyName(name, text, categories)
	}
	return text
}

// isPropertyNameKnownWhenParsing reports whether a property name is an identifier, a string literal, or a computed
// name of a string literal.
func isPropertyNameKnownWhenParsing(name *ast.Node) bool {
	expression := name
	if ast.IsComputedPropertyName(name) {
		expression = name.Expression()
	}
	return ast.IsIdentifier(expression) && expression == name || ast.IsStringLiteralLike(expression)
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

// getKeyOfIndex returns the key of a property name that is known when parsing, written as the index of an access
// on objectType: a string literal in an element access or an indexed access type, or a property name in a
// destructuring pattern, which also converts Object.prototype names as an object literal does. The key is then
// resolved on objectType, as getMemberKey does.
func (c *Checker) getKeyOfIndex(name string, accessNode *ast.Node, objectType *Type) string {
	if !c.hasDialects || accessNode == nil {
		return name
	}
	switch {
	case ast.IsElementAccessExpression(accessNode):
		if argument := accessNode.AsElementAccessExpression().ArgumentExpression; ast.IsStringLiteralLike(argument) {
			return c.getMemberKey(argument, name, objectType, core.CoreIdentifierCategoryProtocol)
		}
	case ast.IsIndexedAccessTypeNode(accessNode):
		if index := accessNode.AsIndexedAccessTypeNode().IndexType; ast.IsLiteralTypeNode(index) && ast.IsStringLiteralLike(index.AsLiteralTypeNode().Literal) {
			return c.getMemberKey(index, name, objectType, core.CoreIdentifierCategoryProtocol)
		}
	case ast.IsPropertyName(accessNode) && accessNode.Parent != nil && ast.IsBindingElement(accessNode.Parent):
		return c.getDestructuringKey(accessNode, name, objectType)
	}
	return name
}

// getDestructuringKey returns the key that a property name in a destructuring pattern means on objects of type t:
// language protocol and Object.prototype names, as in an object literal, and then other names resolved on t.
func (c *Checker) getDestructuringKey(name *ast.Node, text string, t *Type) string {
	if !c.hasDialects {
		return text
	}
	if key := c.getKeyOfPropertyNameNode(name, text, core.CoreIdentifierCategoriesLiteralKey); key != text || !isPropertyNameKnownWhenParsing(name) {
		return key
	}
	return c.getMemberKey(name, text, t, core.CoreIdentifierCategoryNone)
}

// getMemberKey returns the key that a member name, written as text at node, means on a receiver of the given
// type, where the core identifiers of the given categories are core regardless of the receiver. See "Names
// resolved at runtime" in v8-speak's README: a dialect's spelling is the canonical name where the receiver, or
// what it inherits from, has a builtin property of that name, and a canonical name that the dialect spells
// differently is a custom name there. Elsewhere, the name is as written.
func (c *Checker) getMemberKey(node *ast.Node, text string, receiver *Type, categories core.CoreIdentifierCategory) string {
	if !c.hasDialects {
		return text
	}
	file := ast.GetSourceFileOfNode(node)
	if file == nil || file.SourceDialect.IsEnglish() {
		return text
	}
	return c.getMemberKeyInDialect(file.SourceDialect, text, receiver, categories)
}

// getMemberKeyInDialect is getMemberKey for text written in the given dialect.
func (c *Checker) getMemberKeyInDialect(dialect core.SourceDialect, text string, receiver *Type, categories core.CoreIdentifierCategory) string {
	identifiers := core.BuiltinCoreIdentifiers()
	if key := identifiers.SymbolName(dialect, text, categories); key != text || receiver == nil || categories&core.CoreIdentifierCategoryModule != 0 {
		// The namespace objects of modules have no prototype, and no builtin properties.
		return key
	}
	if name := identifiers.Name(dialect, text); name != "" {
		if name != text && c.hasCoreProperty(receiver, name) {
			return name
		}
	} else if identifiers.IsRespelled(dialect, text) && c.hasCoreProperty(receiver, text) {
		return core.CustomName(text)
	}
	return text
}

// hasCoreProperty reports whether objects of type t have a builtin property with the given name, as their own
// property or through what they inherit from. Every member of a union must have it, so that the name means the
// same key whichever member the object is.
func (c *Checker) hasCoreProperty(t *Type, name string) bool {
	t = c.getReducedApparentType(t)
	switch {
	case t.flags&TypeFlagsUnion != 0:
		return core.Every(t.Types(), func(member *Type) bool { return c.hasCoreProperty(member, name) })
	case t.flags&TypeFlagsIntersection != 0:
		return core.Some(t.Types(), func(member *Type) bool { return c.hasCoreProperty(member, name) })
	case t.flags&TypeFlagsObject == 0:
		return false
	}
	prop := c.getPropertyOfType(t, name)
	if prop == nil {
		return false
	}
	return c.isCoreSymbol(prop) || c.hasInheritedCoreProperty(t, name)
}

// hasInheritedCoreProperty reports whether what objects of type t inherit from has a builtin property with the
// given name, which an own property of t may override.
func (c *Checker) hasInheritedCoreProperty(t *Type, name string) bool {
	target := t
	if t.objectFlags&ObjectFlagsReference != 0 {
		target = t.Target()
	}
	for _, base := range c.getBaseTypes(target) {
		if c.hasCoreProperty(base, name) {
			return true
		}
	}
	if baseConstructor := c.getBaseConstructorTypeOfClassStatic(t); baseConstructor != nil && c.hasCoreProperty(baseConstructor, name) {
		return true
	}
	// Every object inherits from Object.prototype, and functions from Function.prototype.
	if prop := c.getPropertyOfObjectType(c.globalObjectType, name); prop != nil && c.isCoreSymbol(prop) {
		return true
	}
	if len(c.getSignaturesOfType(t, SignatureKindCall)) != 0 || len(c.getSignaturesOfType(t, SignatureKindConstruct)) != 0 {
		if prop := c.getPropertyOfObjectType(c.globalFunctionType, name); prop != nil && c.isCoreSymbol(prop) {
			return true
		}
	}
	return false
}

// getBaseConstructorTypeOfClassStatic returns the type of the base class constructor, if t is the static side of
// a class with a base class.
func (c *Checker) getBaseConstructorTypeOfClassStatic(t *Type) *Type {
	if t.symbol == nil || t.symbol.Flags()&ast.SymbolFlagsClass == 0 || t.objectFlags&ObjectFlagsAnonymous == 0 || ast.GetClassExtendsHeritageElement(t.symbol.ValueDeclaration()) == nil {
		return nil
	}
	baseConstructor := c.getBaseConstructorTypeOfClass(c.getDeclaredTypeOfSymbol(t.symbol))
	if baseConstructor.flags&(TypeFlagsObject|TypeFlagsIntersection) == 0 {
		return nil
	}
	return baseConstructor
}

// isCoreSymbol reports whether a property is builtin: whether any of its declarations is.
func (c *Checker) isCoreSymbol(symbol *ast.Symbol) bool {
	return core.Some(symbol.Declarations(), c.isCoreDeclaration)
}

// isCoreDeclaration reports whether a declaration declares something that the engine defines: it is in a default
// library file, or it is a member of the global Console interface, which embedders such as node declare in
// packages of their own (@types/node).
func (c *Checker) isCoreDeclaration(declaration *ast.Node) bool {
	file := ast.GetSourceFileOfNode(declaration)
	if file == nil {
		return false
	}
	if c.program.IsSourceFileDefaultLibrary(file.PathKey()) {
		return true
	}
	parent := declaration.Parent
	if parent == nil || !ast.IsInterfaceDeclaration(parent) || parent.Symbol() == nil {
		return false
	}
	console := c.globals.Get("Console")
	return console != nil && c.getMergedSymbol(parent.Symbol()) == console
}

// getRenamedClassMember returns the symbol of a class member after renameClassMembers, which may rename it.
func (c *Checker) getRenamedClassMember(symbol *ast.Symbol) *ast.Symbol {
	links := c.lateBoundLinks.Get(symbol)
	if links.lateSymbol != nil {
		return links.lateSymbol
	}
	parent := symbol.Parent()
	if parent == nil {
		return symbol
	}
	dialect := c.getDialectOfClassForRenaming(parent)
	if dialect.IsEnglish() || !isRenamableMemberName(dialect, symbol.Name()) {
		return symbol
	}
	if core.Some(symbol.Declarations(), ast.HasStaticModifier) {
		c.getExportsOfSymbol(parent)
	} else {
		c.getMembersOfSymbol(parent)
	}
	// While the members are being resolved, the symbol is not renamed yet, so it is not cached.
	return core.OrElse(links.lateSymbol, symbol)
}

// getDialectOfClassForRenaming returns the dialect of a class whose members renameClassMembers may rename, or English.
func (c *Checker) getDialectOfClassForRenaming(symbol *ast.Symbol) core.SourceDialect {
	declaration := symbol.ValueDeclaration()
	if symbol.Flags()&ast.SymbolFlagsClass == 0 || declaration == nil || !ast.IsClassLike(declaration) || ast.GetClassExtendsHeritageElement(declaration) == nil {
		return core.SourceDialectNone
	}
	return c.getDialectOfNode(declaration)
}

// isRenamableMemberName reports whether a member name, written in the given dialect, may mean another key on some
// base class: a dialect spelling, or a canonical name that the dialect spells differently.
func isRenamableMemberName(dialect core.SourceDialect, name string) bool {
	identifiers := core.BuiltinCoreIdentifiers()
	text := identifiers.Name(dialect, name)
	return text != "" && text != name || identifiers.IsRespelled(dialect, name)
}

// renameClassMembers resolves the names of the instance or static members of a class in a dialect on its base,
// when the class is defined, as v8-speak does: a member spelled like a builtin property of the base class, or of
// the base constructor for a static member, overrides it, and a canonical name that the dialect spells
// differently is a custom name there. Renamed members move from earlySymbols to new symbols in lateSymbols, as
// late-bound members do. It returns earlySymbols without them.
func (c *Checker) renameClassMembers(symbol *ast.Symbol, isStatic bool, earlySymbols ast.SymbolTable, lateSymbols *ast.SymbolTable) ast.SymbolTable {
	if !c.hasDialects {
		return earlySymbols
	}
	dialect := c.getDialectOfClassForRenaming(symbol)
	if dialect.IsEnglish() {
		return earlySymbols
	}
	var receiver *Type
	receiverResolved := false
	result := earlySymbols
	for _, member := range getRenamableClassMembers(symbol.ValueDeclaration(), isStatic) {
		early := member.Symbol()
		if early == nil || early.Name() != declarationKeyText(member) || !isRenamableMemberName(dialect, early.Name()) {
			// The name is a key already, such as a language protocol name.
			continue
		}
		if !receiverResolved {
			receiverResolved = true
			classType := c.getDeclaredTypeOfSymbol(symbol)
			if isStatic {
				if baseConstructor := c.getBaseConstructorTypeOfClass(classType); baseConstructor.flags&(TypeFlagsObject|TypeFlagsIntersection) != 0 {
					receiver = baseConstructor
				}
			} else if baseTypes := c.getBaseTypes(classType); len(baseTypes) != 0 {
				receiver = baseTypes[0]
			}
		}
		if receiver == nil {
			break
		}
		key := c.getMemberKeyInDialect(dialect, early.Name(), receiver, core.CoreIdentifierCategoryNone)
		if key == early.Name() {
			continue
		}
		if other := result.Get(key); other != nil {
			c.error(core.OrElse(ast.GetNameOfDeclaration(member), member), diagnostics.Duplicate_identifier_0, declarationNameText(member))
			continue
		}
		if *lateSymbols == nil {
			*lateSymbols = ast.NewSymbolTable()
		}
		lateSymbol := (*lateSymbols).Get(key)
		if lateSymbol == nil {
			lateSymbol = c.newSymbolEx(ast.SymbolFlagsNone, key, ast.CheckFlagsLate)
			lateSymbol.SetParent(symbol)
			(*lateSymbols).Set(key, lateSymbol)
		}
		c.addDeclarationToLateBoundSymbol(lateSymbol, member, early.Flags())
		if result == earlySymbols {
			result = earlySymbols.Clone()
		}
		result.Delete(early.Name())
	}
	return result
}

// getRenamableClassMembers returns the declarations of the instance or static members of a class whose names are
// known when parsing, including the properties that constructor parameters declare.
func getRenamableClassMembers(class *ast.Node, isStatic bool) []*ast.Node {
	var members []*ast.Node
	for _, member := range class.Members() {
		if ast.IsConstructorDeclaration(member) {
			if !isStatic {
				for _, parameter := range member.Parameters() {
					if ast.IsParameterPropertyDeclaration(parameter, member) && ast.IsIdentifier(parameter.Name()) {
						members = append(members, parameter)
					}
				}
			}
			continue
		}
		if name := member.Name(); name != nil && isStatic == ast.HasStaticModifier(member) && !ast.IsPrivateIdentifier(name) && isPropertyNameKnownWhenParsing(name) {
			members = append(members, member)
		}
	}
	return members
}

// declarationKeyText returns the name of a member as written: the text of an identifier or of a string literal,
// also in a computed name.
func declarationKeyText(member *ast.Node) string {
	name := member.Name()
	if ast.IsComputedPropertyName(name) {
		name = name.Expression()
	}
	return name.Text()
}

// getSourcePropertyForTarget returns the property of source that a builtin reads for targetProp, a property of the
// options or array-likes that the builtin takes: builtins read them in the caller's spelling, resolved on the
// object. The caller is approximated by the file that declares the property of source, so that relations stay
// independent of where they are checked: a key spelled as that file's dialect spells targetProp matches it, and
// the canonical name is a custom name there unless it is a builtin property of source, such as an array's length.
// Other properties match by name.
func (c *Checker) getSourcePropertyForTarget(source *Type, targetProp *ast.Symbol) *ast.Symbol {
	name := targetProp.Name()
	sourceProp := c.getPropertyOfType(source, name)
	if !c.hasDialects || !c.isCoreSymbol(targetProp) {
		return sourceProp
	}
	if sourceProp != nil && (c.isCoreSymbol(sourceProp) || !c.isCustomNameAsWritten(sourceProp)) {
		return sourceProp
	}
	identifiers := core.BuiltinCoreIdentifiers()
	for dialect := core.SourceDialectNone; dialect.IsValid(); dialect++ {
		if text := identifiers.Spelling(dialect, name); text != name {
			if prop := c.getPropertyOfType(source, text); prop != nil && c.getDialectOfSymbol(prop) == dialect && !c.isCoreSymbol(prop) {
				return prop
			}
		}
	}
	return nil
}

// isKnownSourceProperty is isKnownProperty for a property of a source object, by the key that a builtin reads it as:
// see getSourcePropertyForTarget.
func (c *Checker) isKnownSourceProperty(target *Type, prop *ast.Symbol, isComparingJsxAttributes bool) bool {
	name := prop.Name()
	if !c.hasDialects {
		return c.isKnownProperty(target, name, isComparingJsxAttributes)
	}
	dialect := c.getDialectOfSymbol(prop)
	if dialect.IsEnglish() || c.isCoreSymbol(prop) {
		return c.isKnownProperty(target, name, isComparingJsxAttributes)
	}
	identifiers := core.BuiltinCoreIdentifiers()
	if canonical := identifiers.Name(dialect, name); canonical != "" && canonical != name && c.hasCoreTargetProperty(target, canonical) {
		return true
	}
	if c.isCustomNameAsWritten(prop) && c.hasCoreTargetProperty(target, name) {
		// A custom name, which the builtin does not read.
		return false
	}
	return c.isKnownProperty(target, name, isComparingJsxAttributes)
}

// getContextualPropertyKey returns the name of the property of the contextual type t that a property of an object
// literal is contextually typed by: see isKnownSourceProperty.
func (c *Checker) getContextualPropertyKey(prop *ast.Symbol, t *Type) string {
	name := prop.Name()
	if !c.hasDialects {
		return name
	}
	dialect := c.getDialectOfSymbol(prop)
	if dialect.IsEnglish() {
		return name
	}
	if canonical := core.BuiltinCoreIdentifiers().Name(dialect, name); canonical != "" && canonical != name && c.getPropertyOfType(c.getApparentType(t), name) == nil && c.hasCoreTargetProperty(t, canonical) {
		return canonical
	}
	if c.isCustomNameAsWritten(prop) && c.hasCoreTargetProperty(t, name) {
		return core.CustomName(name)
	}
	return name
}

// hasCoreTargetProperty reports whether some object type in target has a builtin property with the given name.
func (c *Checker) hasCoreTargetProperty(target *Type, name string) bool {
	return someType(target, func(t *Type) bool {
		if t.flags&TypeFlagsSubstitution != 0 {
			t = t.AsSubstitutionType().baseType
		}
		if t.flags&TypeFlagsIntersection != 0 {
			return core.Some(t.Types(), func(t *Type) bool { return c.hasCoreTargetProperty(t, name) })
		}
		if t.flags&TypeFlagsObject == 0 {
			return false
		}
		prop := c.getPropertyOfObjectType(t, name)
		return prop != nil && c.isCoreSymbol(prop)
	})
}

// isCustomNameAsWritten reports whether a property is declared under a canonical name that the dialect of its file
// spells differently, written as is. Its key may be a custom name: it is not one that a dialect's spelling was
// converted to, such as a language protocol name or a renamed class member.
func (c *Checker) isCustomNameAsWritten(prop *ast.Symbol) bool {
	declaration := prop.ValueDeclaration()
	if declaration == nil {
		if declarations := prop.Declarations(); len(declarations) != 0 {
			declaration = declarations[0]
		}
	}
	if declaration == nil {
		return false
	}
	dialect := c.getDialectOfNode(declaration)
	if dialect.IsEnglish() {
		return false
	}
	name := ast.GetNameOfDeclaration(declaration)
	if name == nil || !(ast.IsPropertyName(name) && isPropertyNameKnownWhenParsing(name)) {
		return false
	}
	if ast.IsComputedPropertyName(name) {
		name = name.Expression()
	}
	text := name.Text()
	return text == prop.Name() && core.BuiltinCoreIdentifiers().IsRespelled(dialect, text)
}

// getDialectOfSymbol returns the dialect of the file that declares symbol, or English if all files are English.
func (c *Checker) getDialectOfSymbol(symbol *ast.Symbol) core.SourceDialect {
	if !c.hasDialects {
		return core.SourceDialectNone
	}
	declaration := symbol.ValueDeclaration()
	if declaration == nil {
		if declarations := symbol.Declarations(); len(declarations) != 0 {
			declaration = declarations[0]
		}
	}
	return c.getDialectOfNode(declaration)
}

// getDialectOfNode returns the dialect of the file of node, or English without a node or if all files are English.
func (c *Checker) getDialectOfNode(node *ast.Node) core.SourceDialect {
	if !c.hasDialects || node == nil {
		return core.SourceDialectNone
	}
	if file := ast.GetSourceFileOfNode(node); file != nil {
		return file.SourceDialect
	}
	return core.SourceDialectNone
}

// getMemberText returns how the given dialect writes the name of a property of objects of type t: a builtin
// property, or one that overrides it, by the dialect's spelling.
func (c *Checker) getMemberText(dialect core.SourceDialect, prop *ast.Symbol, t *Type) string {
	if dialect.IsEnglish() {
		return ast.SymbolName(prop)
	}
	identifiers := core.BuiltinCoreIdentifiers()
	name := prop.Name()
	if identifiers.IsRespelled(dialect, name) && (identifiers.Categories(name)&core.CoreIdentifierCategoryProtocol != 0 || c.isCoreSymbol(prop) || c.hasCoreProperty(t, name)) {
		return identifiers.Spelling(dialect, name)
	}
	return ast.SymbolName(prop)
}

// getSuggestedMember returns the property of containingType that a missing name, written as text in the given
// dialect, may have meant: compared by how the dialect writes them, and a builtin property where text is its
// canonical name, which the dialect spells differently.
func (c *Checker) getSuggestedMember(dialect core.SourceDialect, text string, containingType *Type, props []*ast.Symbol) *ast.Symbol {
	if dialect.IsEnglish() {
		return c.getSpellingSuggestionForName(text, slices.Values(props), ast.SymbolFlagsValue)
	}
	if core.BuiltinCoreIdentifiers().IsRespelled(dialect, text) && c.hasCoreProperty(containingType, text) {
		if prop := c.getPropertyOfType(containingType, text); prop != nil && slices.Contains(props, prop) {
			return prop
		}
	}
	return c.getSpellingSuggestion(text, slices.Values(props), ast.SymbolFlagsValue, func(prop *ast.Symbol) string {
		return c.getMemberText(dialect, prop, containingType)
	})
}

// getExportKey returns the key that a name written as text at node means among the exports of namespace, in a
// qualified name: as the binder declares them, and among the builtin exports of a namespace such as Intl, resolved
// as on its object.
func (c *Checker) getExportKey(node *ast.Node, text string, namespace *ast.Symbol) string {
	categories := getExportKeyCategoriesOfSymbol(namespace)
	if !c.hasDialects {
		return text
	}
	file := ast.GetSourceFileOfNode(node)
	if file == nil || file.SourceDialect.IsEnglish() {
		return text
	}
	identifiers := core.BuiltinCoreIdentifiers()
	if key := identifiers.SymbolName(file.SourceDialect, text, categories); key != text || IsExternalModuleSymbol(namespace) {
		return key
	}
	exports := c.getExportsOfSymbol(namespace)
	isCoreExport := func(name string) bool {
		export := exports.Get(name)
		return export != nil && c.isCoreSymbol(export)
	}
	if name := identifiers.Name(file.SourceDialect, text); name != "" {
		if name != text && isCoreExport(name) {
			return name
		}
	} else if identifiers.IsRespelled(file.SourceDialect, text) && isCoreExport(text) {
		return core.CustomName(text)
	}
	return text
}

// getSuggestedExport returns an export of namespace that a missing name in a qualified name may have meant, and
// how the name's file writes it: a builtin export of a namespace such as Intl in the dialect's spelling.
func (c *Checker) getSuggestedExport(name *ast.Node, namespace *ast.Symbol) (*ast.Symbol, string) {
	dialect := c.getDialectOfNode(name)
	if dialect.IsEnglish() || IsExternalModuleSymbol(namespace) {
		if suggestion := c.getSuggestedSymbolForNonexistentModule(name, namespace); suggestion != nil {
			return suggestion, c.symbolToString(suggestion)
		}
		return nil, ""
	}
	identifiers := core.BuiltinCoreIdentifiers()
	exports := c.getExportsOfSymbol(namespace)
	exportText := func(export *ast.Symbol) string {
		if identifiers.IsRespelled(dialect, export.Name()) && c.isCoreSymbol(export) {
			return identifiers.Spelling(dialect, export.Name())
		}
		return ast.SymbolName(export)
	}
	if identifiers.IsRespelled(dialect, name.Text()) {
		if export := exports.Get(name.Text()); export != nil && c.isCoreSymbol(export) {
			return export, exportText(export)
		}
	}
	suggestion := c.getSpellingSuggestion(name.Text(), exports.Values(), ast.SymbolFlagsModuleMember, exportText)
	if suggestion == nil {
		return nil, ""
	}
	return suggestion, exportText(suggestion)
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
