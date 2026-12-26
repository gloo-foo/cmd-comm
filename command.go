// Package command provides comm, which compares two sorted inputs line by line.
package command

import (
	"bytes"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Comm compares the lines of its input, which is the first file of comm, with
// the lines of second. Both are sorted by their bytes.
//
//   - C1: A line that only the first input has is in column 1, without a tab in
//     front. A line that only the second input has is in column 2, and a line
//     that both have is in column 3. Equal lines are pairs, the first with the
//     first and so on.
//   - C2: CommSuppressColumn1 (-1), CommSuppressColumn2 (-2) and
//     CommSuppressColumn3 (-3) leave out a column.
//   - C3: A line has one tab in front for each column before its own that is not
//     left out.
//   - C4: An input that is not sorted fails with [patterns.ErrOrder], as
//     [patterns.Align] defines it.
//   - C5: Each line follows as soon as both inputs decide it.
//
// Use gloo.ByteFileSource for a second input that is a file.
func Comm(second gloo.Source[[]byte], options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	return gloo.Pipe(patterns.Align(bytes.Compare, second), patterns.FilterMap(s.render))
}

// render returns the output line of a pair, and whether its column is shown.
func (s Settings) render(p patterns.Pair[[]byte]) ([]byte, bool, error) {
	switch {
	case !p.HasRight:
		return p.Left, !bool(s.isColumn1Hidden), nil
	case !p.HasLeft:
		return indent(p.Right, hidden(s.isColumn1Hidden)), !bool(s.isColumn2Hidden), nil
	default:
		return indent(p.Left, hidden(s.isColumn1Hidden), hidden(s.isColumn2Hidden)), !bool(s.isColumn3Hidden), nil
	}
}

// hidden tells whether a column is left out.
type hidden bool

// indent puts one tab in front of line for each column that is not left out.
func indent(line []byte, columns ...hidden) []byte {
	var tabs []byte
	for _, isHidden := range columns {
		if !isHidden {
			tabs = append(tabs, '\t')
		}
	}
	return append(tabs, line...)
}
