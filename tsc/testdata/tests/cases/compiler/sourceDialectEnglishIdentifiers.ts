// @allowJs: true
// @checkJs: true
// @target: esnext
// @noEmit: true

// @filename: identifiers.ts
//# sourceDialect=ts-spa
const function = 1;
const return = function + 1;
sea class = { if: return, else: 2 };
función new(this_: number, delete: number): number {
    devuelve this_ + delete;
}
const implements = new(class.if, class.else);
exporta { function, implements };

// @filename: identifiers.js
//# sourceDialect=js-spa
const function = 1;
sea class = { if: function, else: 2 };
función new(delete) {
    devuelve delete + class.if;
}
exporta { new };
