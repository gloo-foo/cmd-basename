package command_test

import (
	"fmt"
	"testing"

	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-basename"
)

func TestBasename_NonOptionArgumentIsClassifiedNotFolded(t *testing.T) {
	// A positional argument (a File-convertible string) is not one of
	// basename's options: it must pass through the option fold untouched,
	// leaving the suffix at its default, and the command still maps the
	// piped stream.
	lines, err := testable.TestLines(command.Basename("ignored.txt"), "/usr/local/bin/script.sh\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "script.sh" {
		t.Fatalf("got %q, want [script.sh]", lines)
	}
}

func TestBasename_AbsolutePath(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/usr/local/bin/script.sh\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "script.sh" {
		t.Fatalf("got %q, want [script.sh]", lines)
	}
}

func TestBasename_RelativePath(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "relative/path/file.txt\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "file.txt" {
		t.Fatalf("got %q, want [file.txt]", lines)
	}
}

func TestBasename_FilenameOnly(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "script.sh\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "script.sh" {
		t.Fatalf("got %q, want [script.sh]", lines)
	}
}

func TestBasename_WithSuffix(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".sh")), "/usr/local/bin/script.sh\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "script" {
		t.Fatalf("got %q, want [script]", lines)
	}
}

func TestBasename_SuffixNoMatch(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".txt")), "/usr/local/bin/script.sh\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "script.sh" {
		t.Fatalf("got %q, want [script.sh]", lines)
	}
}

func TestBasename_Root(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "/" {
		t.Fatalf("got %q, want [/]", lines)
	}
}

func TestBasename_Dot(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), ".\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "." {
		t.Fatalf("got %q, want [.]", lines)
	}
}

func TestBasename_DotDot(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "..\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != ".." {
		t.Fatalf("got %q, want [..]", lines)
	}
}

func TestBasename_TrailingSlash(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/path/to/dir/\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "dir" {
		t.Fatalf("got %q, want [dir]", lines)
	}
}

func TestBasename_MultipleLines(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/usr/bin/ls\n/etc/nginx/nginx.conf\n/var/log/app.log\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ls", "nginx.conf", "app.log"}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d", len(lines), len(want))
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("line %d: got %q, want %q", i, lines[i], w)
		}
	}
}

func TestBasename_EmptyInput(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 0 {
		t.Fatalf("got %q, want empty", lines)
	}
}

func TestBasename_EmptySuffix(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix("")), "file.txt\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "file.txt" {
		t.Fatalf("got %q, want [file.txt]", lines)
	}
}

func TestBasename_LongSuffix(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".backup.old")), "document.backup.old\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "document" {
		t.Fatalf("got %q, want [document]", lines)
	}
}

func TestBasename_SuffixLongerThanName(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".txt.backup")), "a.txt\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "a.txt" {
		t.Fatalf("got %q, want [a.txt]", lines)
	}
}

func TestBasename_HiddenFile(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/home/user/.bashrc\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != ".bashrc" {
		t.Fatalf("got %q, want [.bashrc]", lines)
	}
}

func TestBasename_HiddenFileWithSuffix(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".bak")), "/home/user/.config.bak\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != ".config" {
		t.Fatalf("got %q, want [.config]", lines)
	}
}

func TestBasename_DoubleExtension(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".tar.gz")), "archive.tar.gz\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "archive" {
		t.Fatalf("got %q, want [archive]", lines)
	}
}

func TestBasename_DeepPath(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/a/b/c/d/e/f/g/file.txt\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "file.txt" {
		t.Fatalf("got %q, want [file.txt]", lines)
	}
}

func TestBasename_Spaces(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/path/to/file with spaces.txt\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "file with spaces.txt" {
		t.Fatalf("got %q, want [file with spaces.txt]", lines)
	}
}

func TestBasename_SpecialChars(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/path/to/file-name_v2.txt\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "file-name_v2.txt" {
		t.Fatalf("got %q, want [file-name_v2.txt]", lines)
	}
}

func TestBasename_Unicode(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(), "/path/to/\u30d5\u30a1\u30a4\u30eb.txt\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "\u30d5\u30a1\u30a4\u30eb.txt" {
		t.Fatalf("got %q, want [\u30d5\u30a1\u30a4\u30eb.txt]", lines)
	}
}

func TestBasename_UnicodeWithSuffix(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".pdf")), "/path/\u6587\u6863.pdf\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "\u6587\u6863" {
		t.Fatalf("got %q, want [\u6587\u6863]", lines)
	}
}

func TestBasename_LogFileSuffix(t *testing.T) {
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".log")), "/var/log/app.log\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "app" {
		t.Fatalf("got %q, want [app]", lines)
	}
}

func TestBasename_BlankLineYieldsEmpty(t *testing.T) {
	// GNU `basename ''` produces an empty string, not "." — a blank input line
	// must pass through as empty.
	lines, err := testable.TestLines(command.Basename(), "/a/b.txt\n\n/c/d.txt\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"b.txt", "", "d.txt"}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d: %v", len(lines), len(want), lines)
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("line %d: got %q, want %q", i, lines[i], w)
		}
	}
}

func TestBasename_SuffixEqualToNameIsKept(t *testing.T) {
	// GNU basename never empties the name: when the basename equals the suffix,
	// the suffix is left in place. `basename .txt .txt` => ".txt".
	lines, err := testable.TestLines(command.Basename(command.BasenameSuffix(".txt")), ".txt\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != ".txt" {
		t.Fatalf("got %q, want [.txt]", lines)
	}
}

func TestBasename_NoError(t *testing.T) {
	_, err := testable.TestLines(command.Basename(), "anything\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func ExampleBasename() {
	lines, _ := testable.TestLines(command.Basename(), "/usr/local/bin/script.sh\n/var/log/app.log\n")
	for _, line := range lines {
		fmt.Println(line)
	}
	// Output:
	// script.sh
	// app.log
}

func ExampleBasename_suffix() {
	lines, _ := testable.TestLines(command.Basename(command.BasenameSuffix(".sh")), "/usr/local/bin/deploy.sh\n")
	for _, line := range lines {
		fmt.Println(line)
	}
	// Output:
	// deploy
}
