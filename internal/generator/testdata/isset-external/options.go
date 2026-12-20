package testcase

import (
	"github.com/kazhuravlev/options-gen/internal/generator/testdata/isset-external/pkg"
	"github.com/kazhuravlev/options-gen/pkg/isset"
)

// The local file binds `isset` to the package of options-gen while pkg binds
// it to another one: the fields of pkg.Options are resolved through the
// imports of pkg, so Foreign stays an ordinary option.
var _ isset.Fields

type Options pkg.Options
