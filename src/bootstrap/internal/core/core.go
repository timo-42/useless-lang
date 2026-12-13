// Package core defines the private, resolved part of Core needed by RFC 0002.
package core

import "fmt"

type Type uint8

const Exit Type = 1

type Constructor uint8

const (
	Success Constructor = iota + 1
	Failure
)

// Construct is the only expression in the first executable subset.
// Both built-in constructors are nullary.
type Construct struct {
	Constructor Constructor
}

type Function struct {
	Name       string
	Parameters []Type
	Result     Type
	Body       Construct
}

// Validate checks lowered code without consulting syntax or source types.
func Validate(main Function) error {
	if main.Name != "main" || len(main.Parameters) != 0 || main.Result != Exit {
		return fmt.Errorf("invalid Core entry signature")
	}
	switch main.Body.Constructor {
	case Success, Failure:
		// Both constructors have type Exit.
		return nil
	default:
		return fmt.Errorf("unknown Core constructor %d", main.Body.Constructor)
	}
}
