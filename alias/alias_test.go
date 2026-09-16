package alias_test

import (
	"slices"
	"testing"

	"github.com/gloo-foo/testable"

	basename "github.com/gloo-foo/cmd-basename/alias"
)

// The alias package re-exports the constructor and the suffix flag under
// unprefixed names. A mis-wired re-export (Basename bound to the wrong function,
// or Suffix aliased to an unrelated type) compiles cleanly, so only behavior can
// prove the wiring. Each test exercises one re-export and asserts the GNU
// basename output it must produce.

func assertLines(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAlias_BasenameStripsDirectory(t *testing.T) {
	lines, err := testable.TestLines(basename.Basename(), "/usr/local/bin/script.sh\n")
	if err != nil {
		t.Fatal(err)
	}
	assertLines(t, lines, []string{"script.sh"})
}

func TestAlias_SuffixStripsExtension(t *testing.T) {
	// Suffix(".sh") must remove the trailing ".sh" from the basename.
	lines, err := testable.TestLines(basename.Basename(basename.Suffix(".sh")), "/usr/local/bin/script.sh\n")
	if err != nil {
		t.Fatal(err)
	}
	assertLines(t, lines, []string{"script"})
}

func TestAlias_SuffixEqualToNameIsKept(t *testing.T) {
	// GNU basename never empties the name: when the basename equals the suffix,
	// the suffix is left in place. This proves Suffix is wired to the real flag.
	lines, err := testable.TestLines(basename.Basename(basename.Suffix(".txt")), ".txt\n")
	if err != nil {
		t.Fatal(err)
	}
	assertLines(t, lines, []string{".txt"})
}
