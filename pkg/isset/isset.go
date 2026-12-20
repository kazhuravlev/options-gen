// Package isset stores the state behind the IsSet method that options-gen
// generates.
//
// Add a field of type Fields to the options struct and the generator picks it
// up: the constructor, the defaults and every With* setter record the fields
// they assign in it, and the generated IsSet method reads it back.
//
//	type Options struct {
//		name  string
//		isSet isset.Fields
//	}
//
// Fields is a plain value, so every options value carries its own record:
// building or inspecting options from several goroutines is as safe as using
// the struct itself, and copying the struct copies the record.
package isset

import "fmt"

// MaxFields is the number of fields one Fields value can track. options-gen
// refuses to generate the IsSet method for a struct with more fields.
const MaxFields = 128

const wordBits = 64

// Fields records which fields of an options struct have been set, by field
// index. The zero value has no field marked. Two Fields values never share
// state: assigning one copies the record.
type Fields struct {
	words [MaxFields / wordBits]uint64
}

// Set marks the field with index idx as set. It panics when idx is outside
// [0, MaxFields): generated code only passes the field constants it declares.
func (f *Fields) Set(idx int) {
	if idx < 0 || idx >= MaxFields {
		panic(fmt.Sprintf("isset: field index %d is outside [0, %d)", idx, MaxFields))
	}

	f.words[idx/wordBits] |= 1 << (idx % wordBits)
}

// IsSet reports whether Set was called for the field with index idx. An index
// outside [0, MaxFields) is reported as not set.
func (f *Fields) IsSet(idx int) bool {
	if idx < 0 || idx >= MaxFields {
		return false
	}

	return f.words[idx/wordBits]&(1<<(idx%wordBits)) != 0
}
