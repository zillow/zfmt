package zfmtjson

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// Formatter encodes/decodes Go values as JSON using encoding/json/v2 with encoding/json (v1)
// wire compatibility: time.Duration encodes as integer nanoseconds, legacy omitempty semantics
// apply, nil slices and maps marshal as null, map keys are sorted, HTML characters are escaped,
// and object names match struct fields case-insensitively (without ignoring '_' or '-', as in v1).
// v2's stricter checks stay on, so invalid UTF-8 and duplicate object member names are errors
// rather than being repaired or overwritten.
//
// The zero value is ready to use.
type Formatter struct{}

var options = json.JoinOptions(
	jsonv1.DefaultOptionsV1(),
	jsontext.AllowInvalidUTF8(false),
	jsontext.AllowDuplicateNames(false),
)

// Marshal encodes v as json.
func (Formatter) Marshal(v any) ([]byte, error) {
	return json.Marshal(v, options)
}

// Unmarshal decodes json into v.
func (Formatter) Unmarshal(b []byte, v any) error {
	return json.Unmarshal(b, v, options)
}
