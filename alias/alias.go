// Package alias provides unprefixed names for the basename command surface.
//
//	import basename "github.com/gloo-foo/cmd-basename/alias"
//	basename.Basename(basename.Suffix(".sh"))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-basename"
)

// Option is one setting of [Basename].
type Option = command.Option

// Basename re-exports the constructor.
func Basename(options ...Option) gloo.Command[[]byte, []byte] {
	return command.Basename(options...)
}

// Suffix re-exports the -s flag: a suffix to strip from the basename result.
type Suffix = command.BasenameSuffix
