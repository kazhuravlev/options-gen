package testcase

import optfields "github.com/kazhuravlev/options-gen/pkg/isset"

type Options struct {
	name string `option:"mandatory"`
	// port docstring
	port int      `default:"8080"`
	tags []string `option:"variadic=true"`

	// IsSetFields stores which fields were set. The name is free, the type is what matters.
	IsSetFields optfields.Fields
}
