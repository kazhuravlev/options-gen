package pkg

import (
	"github.com/kazhuravlev/options-gen/internal/generator/testdata/isset-external/isset"
	flags "github.com/kazhuravlev/options-gen/pkg/isset"
)

type Options struct {
	Name    string `option:"mandatory"`
	Foreign isset.Fields

	IsSetFields flags.Fields
}
