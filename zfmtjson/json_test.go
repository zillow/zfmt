package zfmtjson

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"

	"github.com/zillow/zfmt/zfmtjson/testdata"
)

func TestFormatter_RoundTrip(t *testing.T) {
	// arrange
	fmtr := Formatter{}
	in := testdata.ExampleJson{Id: "hello"}
	got := testdata.ExampleJson{}

	// act
	b, err := fmtr.Marshal(in)
	require.NoError(t, err)
	err = fmtr.Unmarshal(b, &got)

	// assert
	require.NoError(t, err)
	require.JSONEq(t, `{"Id":"hello"}`, string(b))
	require.Empty(t, cmp.Diff(in, got), "Unmarshal() mismatch (-want +got)")
}

// The tests below pin the wire behavior the formatter keeps from encoding/json (v1), and the
// stricter v2 checks it keeps on, so a change of JSON package or options shows up as a test failure.

func TestFormatter_Marshal_NilSliceAndMapAreNull(t *testing.T) {
	// arrange
	fmtr := Formatter{}
	in := struct {
		Tags   []string
		Labels map[string]string
	}{}

	// act
	b, err := fmtr.Marshal(in)

	// assert
	require.NoError(t, err)
	require.JSONEq(t, `{"Tags":null,"Labels":null}`, string(b))
}

func TestFormatter_Marshal_V1WireCompatibility(t *testing.T) {
	t.Run("time.Duration encodes and decodes as integer nanoseconds", func(t *testing.T) {
		fmtr := Formatter{}
		type payload struct {
			Timeout time.Duration
		}
		in := payload{Timeout: 5 * time.Second}

		b, err := fmtr.Marshal(in)
		require.NoError(t, err)
		require.Equal(t, `{"Timeout":5000000000}`, string(b))

		var got payload
		require.NoError(t, fmtr.Unmarshal(b, &got))
		require.Equal(t, in, got)
	})

	t.Run("legacy omitempty omits zero scalar values", func(t *testing.T) {
		fmtr := Formatter{}
		in := struct {
			Count   int    `json:"count,omitempty"`
			Enabled bool   `json:"enabled,omitempty"`
			Name    string `json:"name,omitempty"`
		}{}

		b, err := fmtr.Marshal(in)
		require.NoError(t, err)
		require.Equal(t, `{}`, string(b))
	})

	t.Run("map keys are sorted deterministically", func(t *testing.T) {
		fmtr := Formatter{}
		in := map[string]int{"d": 4, "b": 2, "a": 1, "c": 3, "e": 5}

		b, err := fmtr.Marshal(in)
		require.NoError(t, err)
		require.Equal(t, `{"a":1,"b":2,"c":3,"d":4,"e":5}`, string(b))
	})

	t.Run("HTML characters are escaped as in v1", func(t *testing.T) {
		fmtr := Formatter{}

		b, err := fmtr.Marshal("<a>&b")
		require.NoError(t, err)
		require.Equal(t, `"\u003ca\u003e\u0026b"`, string(b))
	})

	t.Run("byte arrays marshal as JSON number arrays", func(t *testing.T) {
		fmtr := Formatter{}

		b, err := fmtr.Marshal([3]byte{1, 2, 3})
		require.NoError(t, err)
		require.Equal(t, `[1,2,3]`, string(b))
	})
}

func TestFormatter_Unmarshal_NameMatching(t *testing.T) {
	tests := []struct {
		name   string
		data   string
		wantID string
	}{
		{name: "exact name", data: `{"Id":"x"}`, wantID: "x"},
		{name: "different case matches, as in v1", data: `{"id":"x"}`, wantID: "x"},
		{name: "underscore is not ignored, as in v1", data: `{"i_d":"x"}`, wantID: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			fmtr := Formatter{}
			got := testdata.ExampleJson{}

			// act
			err := fmtr.Unmarshal([]byte(tt.data), &got)

			// assert
			require.NoError(t, err)
			require.Equal(t, tt.wantID, got.Id)
		})
	}
}

// DefaultOptionsV1 enables ReportErrorsWithLegacySemantics for v1-style error types/strings while
// json/v2 error text (such as invalid UTF-8 and duplicate names) may vary its prefix, so wantErr
// matches the stable substring of each message.
func TestFormatter_Marshal_Errors(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		wantErr string
	}{
		{name: "unsupported type", input: make(chan int), wantErr: "unsupported type: chan int"},
		{name: "invalid UTF-8", input: "\xff", wantErr: "invalid UTF-8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			fmtr := Formatter{}

			// act
			_, err := fmtr.Marshal(tt.input)

			// assert
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestFormatter_Unmarshal_Errors(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		wantErr string
	}{
		{name: "truncated json", data: `{"Id":`, wantErr: "unexpected end of JSON input"},
		{name: "invalid UTF-8", data: "{\"Id\":\"\xff\"}", wantErr: "invalid UTF-8"},
		{name: "duplicate object name", data: `{"Id":"a","Id":"b"}`, wantErr: "duplicate object member name"},
		{name: "duplicate name differing only in case", data: `{"Id":"a","id":"b"}`, wantErr: "duplicate object member name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			fmtr := Formatter{}
			got := testdata.ExampleJson{}

			// act
			err := fmtr.Unmarshal([]byte(tt.data), &got)

			// assert
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
