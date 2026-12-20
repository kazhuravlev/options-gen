package testcase

import (
	isset "github.com/kazhuravlev/options-gen/options-gen/testdata/case-20.4-isset-external-struct/isset"
	"github.com/kazhuravlev/options-gen/options-gen/testdata/case-20.4-isset-external-struct/pkg"
)

// The local file binds `isset` to another package: the record field of the
// external struct must still be resolved through the imports of pkg.
var _ = isset.Marker

type Options pkg.Options
