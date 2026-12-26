package command_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	command "github.com/gloo-foo/cmd-comm"
)

// linesOf returns the lines of text, which are separated by spaces.
func linesOf(text string) gloo.Source[[]byte] {
	words := strings.Fields(text)
	lines := make([][]byte, len(words))
	for i, word := range words {
		lines[i] = []byte(word)
	}
	return gloo.SliceSource(lines)
}

// compare returns the output of Comm before its first error, and that error.
func compare(t *testing.T, first, second gloo.Source[[]byte], options ...command.Option) ([]string, error) {
	t.Helper()
	var lines []string
	for item := range gloo.From(t.Context(), first, command.Comm(second, options...)).Chan() {
		if item.Error != nil {
			return lines, item.Error
		}
		lines = append(lines, string(item.Value))
	}
	return lines, nil
}

func TestComm(t *testing.T) {
	const first, second = "apple banana cherry grape", "banana cherry kiwi"
	all := []string{"apple", "\t\tbanana", "\t\tcherry", "grape", "\tkiwi"}
	tests := []struct {
		name, first, second string
		options             []command.Option
		want                []string
	}{
		{name: "C1 three columns", first: first, second: second, want: all},
		{
			name:   "C1 equal lines are pairs",
			first:  "a a a",
			second: "a a b",
			want:   []string{"\t\ta", "\t\ta", "a", "\tb"},
		},
		{name: "C1 no second input", first: "a b", want: []string{"a", "b"}},
		{name: "C1 no first input", second: "a b", want: []string{"\ta", "\tb"}},
		{name: "no input"},
		{name: "C1 the order is that of the bytes", first: "B a", second: "a b", want: []string{"B", "\t\ta", "\tb"}},
		{
			name: "C2 -1", first: first, second: second,
			options: []command.Option{command.CommSuppressColumn1},
			want:    []string{"\tbanana", "\tcherry", "kiwi"},
		},
		{
			name: "C2 -2", first: first, second: second,
			options: []command.Option{command.CommSuppressColumn2},
			want:    []string{"apple", "\tbanana", "\tcherry", "grape"},
		},
		{
			name: "C2 -3", first: first, second: second,
			options: []command.Option{command.CommSuppressColumn3},
			want:    []string{"apple", "grape", "\tkiwi"},
		},
		{
			name: "C3 -1 -2", first: first, second: second,
			options: []command.Option{command.CommSuppressColumn1, command.CommSuppressColumn2},
			want:    []string{"banana", "cherry"},
		},
		{
			name: "the last option counts", first: first, second: second,
			options: []command.Option{
				command.CommSuppressColumn1, command.CommNoSuppressColumn1,
				command.CommSuppressColumn2, command.CommNoSuppressColumn2,
				command.CommSuppressColumn3, command.CommNoSuppressColumn3,
			},
			want: all,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := compare(t, linesOf(tt.first), linesOf(tt.second), tt.options...)
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestComm_NotSorted(t *testing.T) {
	got, err := compare(t, linesOf("b a"), linesOf("c"))
	if !errors.Is(err, patterns.ErrOrder) || !slices.Equal(got, []string{"b"}) {
		t.Errorf("got %q, %v, want the line before the error, and ErrOrder", got, err)
	}
}

// waiting is a source that sends its lines and then waits without an end.
type waiting struct{ lines gloo.Source[[]byte] }

func (w waiting) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(ctx context.Context, send func([]byte) bool, _ func(error)) {
		for item := range w.lines.Stream(ctx).Chan() {
			send(item.Value)
		}
		<-ctx.Done()
	})
}

func TestComm_LinesFollowAtOnce(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	two := gloo.Pipe(command.Comm(waiting{linesOf("a c")}), patterns.Take[[]byte](2))
	got, err := gloo.From(ctx, waiting{linesOf("a b d")}, two).Collect()
	if err != nil || len(got) != 2 || string(got[1]) != "b" {
		t.Errorf("got %q, %v, want 2 lines while both inputs wait", got, err)
	}
}
