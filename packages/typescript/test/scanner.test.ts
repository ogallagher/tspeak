import {
    createScanner,
    identifierToKeywordKind,
    scanSourceDialect,
    ScriptKind,
    SourceDialect,
    SyntaxKind,
} from "@typescript/typescript/ast";
import { createIdentifier } from "@typescript/typescript/ast/factory";
import assert from "node:assert";
import { test } from "node:test";

test("identifierToKeywordKind recognizes reserved, contextual, and type keywords", () => {
    assert.strictEqual(identifierToKeywordKind(createIdentifier("class")), SyntaxKind.ClassKeyword);
    assert.strictEqual(identifierToKeywordKind(createIdentifier("async")), SyntaxKind.AsyncKeyword);
    assert.strictEqual(identifierToKeywordKind(createIdentifier("constructor")), SyntaxKind.ConstructorKeyword);
    assert.strictEqual(identifierToKeywordKind(createIdentifier("string")), SyntaxKind.StringKeyword);
    for (const text of ["ordinary", "immediate", "Class", "__type", "toString", "__proto__", "{"]) {
        assert.strictEqual(identifierToKeywordKind(createIdentifier(text)), /*expected*/ undefined);
    }
    const scanner = createScanner(/*skipTrivia*/ true);
    scanner.setText("\\u0074ype");
    scanner.scan();
    assert.strictEqual(identifierToKeywordKind(createIdentifier(scanner.getTokenValue())), SyntaxKind.TypeKeyword);
});

test("the scanner recognizes immediate as an identifier", () => {
    const scanner = createScanner(/*skipTrivia*/ true);
    scanner.setText("immediate value");
    assert.strictEqual(scanner.scan(), SyntaxKind.Identifier);
    assert.strictEqual(scanner.getTokenValue(), "immediate");
    assert.strictEqual(scanner.scan(), SyntaxKind.Identifier);
});

test("the scanner rejects non-whitespace Unicode separators", () => {
    for (const skipTrivia of [false, true]) {
        for (const character of ["\u0085", "\u200b"]) {
            const scanner = createScanner(skipTrivia);
            scanner.setText(`var${character}x`);
            assert.strictEqual(scanner.scan(), SyntaxKind.VarKeyword);
            assert.strictEqual(scanner.scan(), SyntaxKind.Unknown);
            assert.strictEqual(scanner.getTokenStart(), 3);
            assert.strictEqual(scanner.getTokenEnd(), 4);
            assert.strictEqual(scanner.getTokenText(), character);
            assert.strictEqual(scanner.scan(), SyntaxKind.Identifier);
        }

        const scanner = createScanner(skipTrivia);
        scanner.setText("var\u200ax");
        assert.strictEqual(scanner.scan(), SyntaxKind.VarKeyword);
        if (skipTrivia) {
            assert.strictEqual(scanner.scan(), SyntaxKind.Identifier);
            assert.strictEqual(scanner.getTokenText(), "x");
        }
        else {
            assert.strictEqual(scanner.scan(), SyntaxKind.WhitespaceTrivia);
            assert.strictEqual(scanner.getTokenStart(), 3);
            assert.strictEqual(scanner.getTokenEnd(), 4);
            assert.strictEqual(scanner.getTokenText(), "\u200a");
            assert.strictEqual(scanner.scan(), SyntaxKind.Identifier);
        }
    }
});

test("scanJsDocToken respects a range ending in a hyphen", () => {
    const text = "/** x-yy";
    const scanner = createScanner(/*skipTrivia*/ true);
    scanner.setText(text);

    scanner.scanRange(3, text.length - 5, () => {
        const tokens = [];
        while (scanner.scanJsDocToken() !== SyntaxKind.EndOfFile) {
            tokens.push([scanner.getToken(), scanner.getTokenText()]);
        }
        assert.deepStrictEqual(tokens, [
            [SyntaxKind.WhitespaceTrivia, " "],
            [SyntaxKind.Identifier, "x-"],
        ]);
    });
});

test("the scanner follows its source dialect", () => {
    const scan = (text: string, dialect: SourceDialect) => {
        const scanner = createScanner(/*skipTrivia*/ true);
        scanner.setSourceDialect(dialect);
        scanner.setText(text);
        const tokens: [SyntaxKind, string][] = [];
        for (let kind = scanner.scan(); kind !== SyntaxKind.EndOfFile; kind = scanner.scan()) {
            tokens.push([kind, scanner.getTokenValue()]);
        }
        return tokens;
    };
    assert.deepStrictEqual(scan("función vacío funci\\u00f3n function type interfaz toString constructor", SourceDialect.Spa), [
        [SyntaxKind.FunctionKeyword, "función"],
        [SyntaxKind.VoidKeyword, "vacío"],
        [SyntaxKind.FunctionKeyword, "función"],
        [SyntaxKind.Identifier, "function"],
        // Keywords that the dialect does not spell keep their English spelling.
        [SyntaxKind.TypeKeyword, "type"],
        [SyntaxKind.InterfaceKeyword, "interfaz"],
        [SyntaxKind.Identifier, "toString"],
        [SyntaxKind.ConstructorKeyword, "constructor"],
    ]);
    // Keywords are not normalized: an NFD spelling is an identifier.
    assert.deepStrictEqual(scan("funcio\u0301n", SourceDialect.Spa), [[SyntaxKind.Identifier, "funcio\u0301n"]]);
    assert.deepStrictEqual(scan("function función", SourceDialect.Eng), [
        [SyntaxKind.FunctionKeyword, "function"],
        [SyntaxKind.Identifier, "función"],
    ]);
    assert.strictEqual(createScanner(/*skipTrivia*/ true).getSourceDialect(), SourceDialect.None);
});

test("identifierToKeywordKind follows a source dialect", () => {
    assert.strictEqual(identifierToKeywordKind(createIdentifier("función"), SourceDialect.Spa), SyntaxKind.FunctionKeyword);
    assert.strictEqual(identifierToKeywordKind(createIdentifier("readonly"), SourceDialect.Spa), SyntaxKind.ReadonlyKeyword);
    assert.strictEqual(identifierToKeywordKind(createIdentifier("function"), SourceDialect.Spa), /*expected*/ undefined);
    assert.strictEqual(identifierToKeywordKind(createIdentifier("función")), /*expected*/ undefined);
});

test("scanSourceDialect reads the sourceDialect magic comment", () => {
    const cases: [string, ScriptKind, SourceDialect][] = [
        ["const x = 1;", ScriptKind.TS, SourceDialect.None],
        ["//# sourceDialect=ts-spa\nconst x = 1;", ScriptKind.TS, SourceDialect.Spa],
        ["//@ sourceDialect = js-spa \t\n", ScriptKind.TS, SourceDialect.Spa],
        ["//# sourceDialect=ts-eng\n", ScriptKind.TSX, SourceDialect.Eng],
        ["#!/usr/bin/env node\n/* a */\n//# sourceDialect=js-spa\n", ScriptKind.JS, SourceDialect.Spa],
        ["//# sourceDialect=ts-spa\n", ScriptKind.JS, SourceDialect.None],
        ["//# sourceDialect=js-spa\n{}", ScriptKind.JSON, SourceDialect.None],
        ["//# sourceDialect=ts-unknown\n//# sourceDialect=ts-spa\n", ScriptKind.TS, SourceDialect.Spa],
        ["//# sourceDialect=ts-spa\n//# sourceDialect=ts-eng\n", ScriptKind.TS, SourceDialect.Spa],
        ["//#  sourceDialect=ts-spa\n", ScriptKind.TS, SourceDialect.None],
        ["//# sourceDialect ts-spa\n", ScriptKind.TS, SourceDialect.None],
        ["const x = 1;\n//# sourceDialect=ts-spa\n", ScriptKind.TS, SourceDialect.None],
    ];
    for (const [text, scriptKind, expected] of cases) {
        assert.strictEqual(scanSourceDialect(text, scriptKind), expected, text);
    }
    // A file without a sourceDialect comment gets the default.
    assert.strictEqual(scanSourceDialect("función f() {}", ScriptKind.TS, SourceDialect.Spa), SourceDialect.Spa);
    assert.strictEqual(scanSourceDialect("//# sourceDialect=ts-eng\n", ScriptKind.TS, SourceDialect.Spa), SourceDialect.Eng);
    assert.strictEqual(scanSourceDialect("{}", ScriptKind.JSON, SourceDialect.Spa), SourceDialect.None);
});
