package basename_test

import (
	"fmt"

	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-basename"
)

func ExampleBasename_basic() {
	// echo "/path/to/file.txt" | basename
	output, _ := testable.Test(command.Basename(), "/path/to/file.txt\n")
	fmt.Print(output)
	// Output:
	// file.txt
}
