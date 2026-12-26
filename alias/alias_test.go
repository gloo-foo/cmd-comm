package alias_test

import (
	"slices"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/testable"

	comm "github.com/gloo-foo/cmd-comm/alias"
)

// The alias package gives the names of the command package without their
// prefix. A wrong name compiles, so each test checks the output of one name.
func TestAlias(t *testing.T) {
	all := []string{"a", "\t\tb", "\tc"}
	tests := []struct {
		name    string
		options []comm.Option
		want    []string
	}{
		{name: "default", want: all},
		{name: "SuppressColumn1", options: []comm.Option{comm.SuppressColumn1}, want: []string{"\tb", "c"}},
		{name: "SuppressColumn2", options: []comm.Option{comm.SuppressColumn2}, want: []string{"a", "\tb"}},
		{name: "SuppressColumn3", options: []comm.Option{comm.SuppressColumn3}, want: []string{"a", "\tc"}},
		{
			name:    "the opposites",
			options: []comm.Option{comm.NoSuppressColumn1, comm.NoSuppressColumn2, comm.NoSuppressColumn3},
			want:    all,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			second := gloo.SliceSource([][]byte{[]byte("b"), []byte("c")})
			got, err := testable.TestLines(comm.Comm(second, tt.options...), "a\nb\n")
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
