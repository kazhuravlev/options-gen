package pkg

import "github.com/kazhuravlev/options-gen/pkg/isset"

// Only exported fields are reachable from the package that declares
// `type Options pkg.Options`, so the record field is exported too.
type Options struct {
	Name string `option:"mandatory"`
	Port int

	IsSetFields isset.Fields
}
