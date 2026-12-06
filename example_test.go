package errorz_test

import (
	"errors"
	"fmt"

	"github.com/gokern/werr/v2"

	"github.com/gokern/errorz"
)

// The application owns the kinds, the param keys and the catalog.
const (
	exNotFound errorz.Kind = "NotFound"
	exConflict errorz.Kind = "Conflict"

	exParamID errorz.ParamKey = "id"
)

var (
	errDisk  = errors.New("disk on fire")
	errReset = errors.New("connection reset")

	errMemberNotFound = errorz.New("member.not_found", exNotFound, "workspace member not found")
	errMemberExists   = errorz.New("member.exists", exConflict, "member already exists")
)

func ExampleResolve() {
	err := werr.Wrap(errMemberNotFound.WithParam(exParamID, "42"))

	r := errorz.Resolve(err)
	fmt.Println(r.Code, r.Kind, r.Params[exParamID])
	fmt.Println(r.Detail)
	fmt.Println(errorz.Resolve(errDisk) == nil)
	// Output:
	// member.not_found NotFound 42
	// workspace member not found
	// true
}

// Classification plus a cause: the sentinel goes first and wins, whether or
// not either side carries params.
func ExampleResolve_join() {
	cause := fmt.Errorf("select member: %w", errReset)

	err := werr.Wrap(errors.Join(errMemberNotFound, cause))
	fmt.Println(errorz.Resolve(err).Code)

	both := errors.Join(errMemberNotFound, errMemberExists.WithParam(exParamID, "42"))
	fmt.Println(errorz.Resolve(both).Code)
	// Output:
	// member.not_found
	// member.not_found
}

func ExampleRegistry() {
	for _, def := range errorz.Registry() {
		if def == errMemberNotFound || def == errMemberExists {
			fmt.Println(def.Code(), def.Kind())
		}
	}
	// Output:
	// member.not_found NotFound
	// member.exists Conflict
}

func ExampleCut() {
	fmt.Println(errorz.Cut("short", 16))
	fmt.Println(errorz.Cut("a value that runs past the limit", 7))
	// Output:
	// short
	// a value [truncated]
}
