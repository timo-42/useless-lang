// Package std bundles the Useless standard library with the bootstrap compiler.
package std

import "embed"

// Sources contains module paths relative to std.
//
//go:embed *.ul
var Sources embed.FS
