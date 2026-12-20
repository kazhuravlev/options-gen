package isset_test

import (
	"testing"

	"github.com/kazhuravlev/options-gen/pkg/isset"
	"github.com/stretchr/testify/assert"
)

func TestFields(t *testing.T) {
	t.Parallel()

	t.Run("zero value has nothing set", func(t *testing.T) {
		t.Parallel()

		var fields isset.Fields
		for idx := range isset.MaxFields {
			assert.False(t, fields.IsSet(idx), "field %d", idx)
		}
	})

	t.Run("set marks only the given field", func(t *testing.T) {
		t.Parallel()

		var fields isset.Fields
		marked := map[int]bool{0: true, 63: true, 64: true, isset.MaxFields - 1: true}
		for idx := range marked {
			fields.Set(idx)
		}

		for idx := range isset.MaxFields {
			assert.Equal(t, marked[idx], fields.IsSet(idx), "field %d", idx)
		}
	})

	t.Run("an index outside the range is not set", func(t *testing.T) {
		t.Parallel()

		var fields isset.Fields
		assert.False(t, fields.IsSet(-1))
		assert.False(t, fields.IsSet(isset.MaxFields))
	})

	t.Run("set panics outside the range", func(t *testing.T) {
		t.Parallel()

		var fields isset.Fields
		assert.PanicsWithValue(t, "isset: field index -1 is outside [0, 128)", func() { fields.Set(-1) })
		assert.PanicsWithValue(t, "isset: field index 128 is outside [0, 128)", func() { fields.Set(isset.MaxFields) })
	})

	t.Run("a copy gets its own record", func(t *testing.T) {
		t.Parallel()

		var original isset.Fields
		original.Set(1)

		copied := original
		copied.Set(2)

		assert.True(t, copied.IsSet(1))
		assert.True(t, copied.IsSet(2))
		assert.True(t, original.IsSet(1))
		assert.False(t, original.IsSet(2))
	})
}
