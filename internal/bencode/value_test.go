package bencode

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

type file struct {
	Length int64    `bencode:"length"`
	Path   []string `bencode:"path"`
}

type info struct {
	Name  string `bencode:"name"`
	Files []file `bencode:"files"`
}

type torrent struct {
	Announce string `bencode:"announce"`
	Skipped  string
	Info     info `bencode:"info"`
}

type name string

type scalars struct {
	S     string   `bencode:"s"`
	N     int64    `bencode:"n"`
	L     []int64  `bencode:"l"`
	Named name     `bencode:"named"`
	Grid  [][]name `bencode:"grid"`
}

// dict and list keep the test data short.
type dict = map[string]Value

func list(v ...Value) List { return List{Value: v} }

func TestUnmarshalSuccess(t *testing.T) {
	tests := []struct {
		name string
		data dict
		dst  any
		want any
	}{
		{
			name: "scalars, lists and named types",
			data: dict{
				"s": String{"hello"}, "n": Integer{-42},
				"l": list(Integer{1}, Integer{2}), "named": String{"x"},
				"grid": list(list(String{"a"}), list()),
			},
			dst:  &scalars{},
			want: &scalars{S: "hello", N: -42, L: []int64{1, 2}, Named: "x", Grid: [][]name{{"a"}, {}}},
		},
		{
			name: "int64 limits",
			data: dict{"n": Integer{math.MinInt64}, "l": list(Integer{math.MaxInt64})},
			dst:  &scalars{},
			want: &scalars{N: math.MinInt64, L: []int64{math.MaxInt64}},
		},
		{
			name: "nested structs, untagged field in the middle",
			data: dict{
				"announce": String{"url"},
				"Skipped":  String{"ignored"},
				"info": Dict{dict{
					"name":  String{"dir"},
					"files": list(Dict{dict{"length": Integer{7}, "path": list(String{"a"}, String{"b"})}}),
				}},
			},
			dst:  &torrent{Skipped: "keep"},
			want: &torrent{Announce: "url", Skipped: "keep", Info: info{Name: "dir", Files: []file{{Length: 7, Path: []string{"a", "b"}}}}},
		},
		{
			name: "missing keys keep existing values, extra keys ignored",
			data: dict{"unknown": Integer{1}},
			dst:  &scalars{S: "old", N: 5},
			want: &scalars{S: "old", N: 5},
		},
		{
			name: "empty list replaces existing slice",
			data: dict{"l": list()},
			dst:  &scalars{L: []int64{9}},
			want: &scalars{L: []int64{}},
		},
		{
			name: "untagged unexported field is skipped",
			data: dict{"a": String{"v"}},
			dst: &struct {
				hidden string
				A      string `bencode:"a"`
			}{},
			want: &struct {
				hidden string
				A      string `bencode:"a"`
			}{A: "v"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Unmarshal(Dict{tt.data}, tt.dst); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(tt.dst, tt.want) {
				t.Errorf("got %#v, want %#v", tt.dst, tt.want)
			}
		})
	}
}

func TestUnmarshalErrors(t *testing.T) {
	const badDst = "non-nil pointer to a struct"
	empty := Dict{dict{}}
	one := func(k string, v Value) Dict { return Dict{dict{k: v}} }
	var nilPtr *scalars
	ptr := &scalars{}
	number := 0

	tests := []struct {
		name    string
		data    Value
		dst     any
		wantErr string
	}{
		{"nil dst", empty, nil, badDst},
		{"non-pointer", empty, scalars{}, badDst},
		{"nil pointer", empty, nilPtr, badDst},
		{"pointer to int", empty, &number, badDst},
		{"pointer to pointer", empty, &ptr, badDst},
		{"nil data", nil, &scalars{}, "has to be a dictionary"},
		{"non-dict data", String{"x"}, &scalars{}, "has to be a dictionary"},
		{"wrong type for string", one("s", Integer{1}), &scalars{}, "as String"},
		{"wrong type for int", one("n", String{"1"}), &scalars{}, "as Integer"},
		{"wrong type for slice", one("l", String{"x"}), &scalars{}, "as List"},
		{"wrong type for struct", one("info", list()), &torrent{}, "as Dict"},
		{"wrong element type", one("l", list(Integer{1}, String{"x"})), &scalars{}, "as Integer"},
		{"nil list element", one("l", list(nil)), &scalars{}, "as Integer"},
		{"deeply nested error", one("info", one("files", list(one("length", String{"x"})))), &torrent{}, "as Integer"},
		{"plain int unsupported", one("a", Integer{1}), &struct {
			A int `bencode:"a"`
		}{}, "type: int."},
		{"pointer field unsupported", one("a", String{"x"}), &struct {
			A *string `bencode:"a"`
		}{}, "type: ptr."},
		{"tagged unexported field", one("a", String{"x"}), &struct {
			a string `bencode:"a"`
		}{}, "unsettable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Unmarshal(tt.data, tt.dst)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("got error %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

// A failure can leave dst partly filled, but a failing slice is not assigned.
func TestUnmarshalPartialFill(t *testing.T) {
	dst := &scalars{L: []int64{9}}
	err := Unmarshal(Dict{dict{"s": String{"set"}, "l": list(Integer{1}, String{"x"})}}, dst)
	if err == nil {
		t.Fatal("expected an error")
	}
	want := &scalars{S: "set", L: []int64{9}}
	if !reflect.DeepEqual(dst, want) {
		t.Errorf("got %#v, want %#v", dst, want)
	}
}
