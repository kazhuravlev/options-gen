package generator_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kazhuravlev/options-gen/internal/ctype"
	"github.com/kazhuravlev/options-gen/internal/generator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// issetSource builds an options file that imports the isset package under the given alias.
func issetSource(alias, body string) string {
	return "package test\n\nimport " + alias + " \"github.com/kazhuravlev/options-gen/pkg/isset\"\n\n" +
		"type Options struct {\n" + body + "}\n"
}

func TestGetOptionSpec_IssetField(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		source      string
		wantField   string
		wantOptions []string
		wantErr     string
	}{
		{
			name:        "unexported field",
			source:      issetSource("", "\tname string\n\tisSet isset.Fields\n"),
			wantField:   "isSet",
			wantOptions: []string{"name"},
			wantErr:     "",
		},
		{
			name:        "exported field without the visibility warning",
			source:      issetSource("", "\tname string\n\tIsSetFields isset.Fields\n"),
			wantField:   "IsSetFields",
			wantOptions: []string{"name"},
			wantErr:     "",
		},
		{
			name:        "field position does not matter",
			source:      issetSource("", "\tisSet isset.Fields\n\tname string\n\tport int\n"),
			wantField:   "isSet",
			wantOptions: []string{"name", "port"},
			wantErr:     "",
		},
		{
			name:        "aliased import",
			source:      issetSource("flags", "\tname string\n\tisSet flags.Fields\n"),
			wantField:   "isSet",
			wantOptions: []string{"name"},
			wantErr:     "",
		},
		{
			name:        "tags on the field are ignored",
			source:      issetSource("", "\tname string\n\tisSet isset.Fields `option:\"-\"`\n"),
			wantField:   "isSet",
			wantOptions: []string{"name"},
			wantErr:     "",
		},
		{
			name: "another package called isset is an ordinary option",
			source: "package test\n\nimport \"example.com/other/isset\"\n\n" +
				"type Options struct {\n\tname string\n\tisSet isset.Fields\n}\n",
			wantField:   "",
			wantOptions: []string{"name", "isSet"},
			wantErr:     "",
		},
		{
			name:        "pointer",
			source:      issetSource("", "\tname string\n\tisSet *isset.Fields\n"),
			wantField:   "",
			wantOptions: nil,
			wantErr:     "field `isSet`: the isset.Fields field must not be a pointer",
		},
		{
			name:        "embedded",
			source:      issetSource("", "\tname string\n\tisset.Fields\n"),
			wantField:   "",
			wantOptions: nil,
			wantErr:     "the isset.Fields field must be named",
		},
		{
			name:        "two fields",
			source:      issetSource("", "\tfirst isset.Fields\n\tname string\n\tsecond isset.Fields\n"),
			wantField:   "",
			wantOptions: nil,
			wantErr:     "several fields of type isset.Fields (`first`, `second`)",
		},
		{
			name:        "two names in one declaration",
			source:      issetSource("", "\tfirst, second isset.Fields\n"),
			wantField:   "",
			wantOptions: nil,
			wantErr:     "several fields of type isset.Fields, only one is allowed",
		},
		{
			name:        "dot import",
			source:      issetSource(".", "\tname string\n\tisSet Fields\n"),
			wantField:   "",
			wantOptions: nil,
			wantErr:     "field `isSet`: import the isset package with a name, a dot import is not supported",
		},
		{
			name:        "named IsSet",
			source:      issetSource("", "\tname string\n\tIsSet isset.Fields\n"),
			wantField:   "",
			wantOptions: nil,
			wantErr:     "field `IsSet`: the isset.Fields field cannot be named `IsSet`",
		},
		{
			name:        "named Validate",
			source:      issetSource("", "\tname string\n\tValidate isset.Fields\n"),
			wantField:   "",
			wantOptions: nil,
			wantErr:     "field `Validate`: the isset.Fields field cannot be named `Validate`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			filePath := filepath.Join(t.TempDir(), "options.go")
			require.NoError(t, os.WriteFile(filePath, []byte(tt.source), ctype.DefaultPermission))

			res, err := generator.GetOptionSpec(filePath, "Options", "default", false, nil)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantField, res.IsSetField)
			assert.Empty(t, res.Warnings)

			fields := make([]string, 0, len(res.Spec.Options))
			for _, opt := range res.Spec.Options {
				fields = append(fields, opt.Field)
			}

			assert.Equal(t, tt.wantOptions, fields)
		})
	}
}

// The record field of an external struct is resolved through the imports of
// the file that declares it, not through the merged imports of both files.
func TestGetOptionSpec_IssetField_ExternalStruct(t *testing.T) {
	t.Parallel()

	res, err := generator.GetOptionSpec("testdata/isset-external/options.go", "Options", "default", false, nil)
	require.NoError(t, err)
	assert.Equal(t, "IsSetFields", res.IsSetField)

	fields := make([]string, 0, len(res.Spec.Options))
	for _, opt := range res.Spec.Options {
		fields = append(fields, opt.Field)
	}

	assert.Equal(t, []string{"Name", "Foreign"}, fields)
}
