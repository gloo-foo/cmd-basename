package command

// BasenameSuffix is the -s flag: a suffix to strip from the basename result.
type BasenameSuffix string

// flags holds basename command options.
type flags struct {
	suffix BasenameSuffix
}

// fold partitions opts: basename's own option values are folded into the flag
// set, and every other argument is passed through unchanged for the
// framework's positional classifier.
func fold(opts []any) (flags, []any) {
	var f flags
	rest := make([]any, 0, len(opts))
	for _, o := range opts {
		switch v := o.(type) {
		case BasenameSuffix:
			f.suffix = v
		default:
			rest = append(rest, o)
		}
	}
	return f, rest
}
