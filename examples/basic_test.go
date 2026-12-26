package comm_test

import (
	"context"
	"os"

	gloo "github.com/gloo-foo/framework"
	"github.com/spf13/afero"

	command "github.com/gloo-foo/cmd-comm"
)

// compareFruits writes the output of comm for the two files of testdata.
func compareFruits(options ...command.Option) {
	disk := afero.NewOsFs()
	first := gloo.ByteFileSource(disk, []gloo.File{"testdata/fruits1.txt"})
	second := gloo.ByteFileSource(disk, []gloo.File{"testdata/fruits2.txt"})
	_, err := gloo.Into(context.Background(), first, command.Comm(second, options...), gloo.ByteWriteTo(os.Stdout))
	if err != nil {
		panic(err)
	}
}

func ExampleComm() {
	// comm fruits1.txt fruits2.txt
	compareFruits()
	// Output:
	// apple
	// 		banana
	// 		cherry
	// 	kiwi
}

func ExampleComm_commonOnly() {
	// comm -12 fruits1.txt fruits2.txt
	compareFruits(command.CommSuppressColumn1, command.CommSuppressColumn2)
	// Output:
	// banana
	// cherry
}

func ExampleComm_uniqueOnly() {
	// comm -3 fruits1.txt fruits2.txt
	compareFruits(command.CommSuppressColumn3)
	// Output:
	// apple
	// 	kiwi
}
