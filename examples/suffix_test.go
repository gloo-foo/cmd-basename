package basename_test

import (
	"fmt"

	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-basename"
)

func ExampleBasename_suffix() {
	// echo "/path/to/file.txt" | basename -s .txt
	output, _ := testable.Test(command.Basename(command.BasenameSuffix(".txt")), "/path/to/file.txt\n")
	fmt.Print(output)
	// Output:
	// file
}
