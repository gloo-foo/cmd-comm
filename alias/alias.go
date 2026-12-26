// Package alias provides unprefixed names for comm command flags.
//
//	import comm "github.com/gloo-foo/cmd-comm/alias"
//	comm.Comm(second, comm.SuppressColumn1)
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-comm"
)

// Option is one setting of [Comm].
type Option = command.Option

// Comm compares two sorted inputs line by line; see the command package.
func Comm(second gloo.Source[[]byte], options ...Option) gloo.Command[[]byte, []byte] {
	return command.Comm(second, options...)
}

// -1 flag: suppress column 1 (lines only in the first input)
const SuppressColumn1 = command.CommSuppressColumn1

// default: keep column 1
const NoSuppressColumn1 = command.CommNoSuppressColumn1

// -2 flag: suppress column 2 (lines only in the second input)
const SuppressColumn2 = command.CommSuppressColumn2

// default: keep column 2
const NoSuppressColumn2 = command.CommNoSuppressColumn2

// -3 flag: suppress column 3 (lines in both inputs)
const SuppressColumn3 = command.CommSuppressColumn3

// default: keep column 3
const NoSuppressColumn3 = command.CommNoSuppressColumn3
