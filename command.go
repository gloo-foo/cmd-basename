package command

import (
	"path/filepath"
	"strings"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// filePath is one input line interpreted as a filesystem path.
type filePath string

// fileName is a path's final component, the value basename works on.
type fileName string

// Basename returns a Command that strips the directory component from each input
// path, equivalent to the Unix basename(1) utility. An optional suffix is
// removed from the result.
//
// Flags:
//   - BasenameSuffix (-s): suffix to strip from the basename result
func Basename(opts ...any) gloo.Command[[]byte, []byte] {
	f, rest := fold(opts)
	gloo.NewParameters[gloo.File, struct{}](rest...)
	return patterns.Map(func(line []byte) ([]byte, error) {
		return []byte(stripSuffix(base(filePath(line)), f.suffix)), nil
	})
}

// base returns the final path component of path, matching GNU basename: the
// empty path maps to the empty string (filepath.Clean would otherwise yield ".").
func base(path filePath) fileName {
	if path == "" {
		return ""
	}
	return fileName(filepath.Base(filepath.Clean(string(path))))
}

// stripSuffix removes suffix from name only when doing so leaves a non-empty
// result, matching GNU basename: `basename .txt .txt` yields ".txt", not "".
func stripSuffix(name fileName, suffix BasenameSuffix) fileName {
	if removable(name, suffix) {
		return fileName(strings.TrimSuffix(string(name), string(suffix)))
	}
	return name
}

// removable reports whether suffix can be stripped from name. A suffix equal to
// the whole name, or absent from it, is left in place.
func removable(name fileName, suffix BasenameSuffix) bool {
	return suffix != "" && string(name) != string(suffix) && strings.HasSuffix(string(name), string(suffix))
}
