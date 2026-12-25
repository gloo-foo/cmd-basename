package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Basename].
type Option = gloo.Option[Settings]

// BasenameSuffix is the -s flag: a suffix to strip from the basename result.
type BasenameSuffix string

// Settings is what the options of one [Basename] call select.
type Settings struct {
	suffix BasenameSuffix
}

// Configure returns the settings with v in effect.
func (v BasenameSuffix) Configure(s Settings) Settings { s.suffix = v; return s }
