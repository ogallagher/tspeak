package fourslash_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/fourslash"
	"github.com/microsoft/TypeScript/tsc/internal/testutil"
)

func TestFindAllRefsParameterPropertyDialect(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// In a dialect, a parameter property's key can differ from the parameter's name: a protocol name converts
	// when parsing, and a member of a class with a builtin base is renamed on that base. Matching references by
	// the dialect's spelling, so that `valor` finds the property `value`, is ogallagher/tspeak#12.
	const content = `
// @lib: esnext
// @filename: clases.ts
//# sourceDialect=js-spa
exporta {};

clase Caja {
  constructor(público [|valor|]: number) {
    [|valor|]++;
  }
}
nuevo Caja(1).[|valor|];

clase MiError extiende Error {
  constructor(override [|mensaje|]: string) {
    super([|mensaje|]);
  }
}
nuevo MiError("x").[|mensaje|];
`

	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyBaselineFindAllReferences(t)
}
