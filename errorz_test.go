package errorz_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gokern/errorz"
)

// wrap adds call-site context the way an application does.
func wrap(err error) error {
	return fmt.Errorf("context: %w", err)
}

const (
	kindMissing  errorz.Kind = "Missing"
	kindConflict errorz.Kind = "Conflict"

	paramID   errorz.ParamKey = "id"
	paramName errorz.ParamKey = "name"
)

var (
	errMissing  = errorz.New(codeMissing, kindMissing, "thing not found")
	errConflict = errorz.New(codeConflict, kindConflict, "thing already exists")
	errForeign  = errDisk
	errOther    = errors.New("other")
)

const (
	codeMissing  = "thing.missing"
	codeConflict = "thing.conflict"
)

func TestSentinelAccessors(t *testing.T) {
	t.Parallel()

	assert.Equal(t, codeMissing, errMissing.Code())
	assert.Equal(t, kindMissing, errMissing.Kind())
	assert.Equal(t, "thing not found", errMissing.Error())
}

// The detail text is the wire text of every service: attaching params or
// wrapping must not change what the definition itself reports.
func TestErrorTextIsTheDetail(t *testing.T) {
	t.Parallel()

	withParam := errMissing.WithParam(paramID, "42")
	withParams := errMissing.WithParams(map[errorz.ParamKey]string{paramID: "42", paramName: "x"})

	assert.Equal(t, "thing not found", withParam.Error())
	assert.Equal(t, "thing not found", withParams.Error())
	assert.Equal(t, "thing not found", errMissing.WithParams(nil).Error())
}

func TestWithParamsKeepsSentinelIdentity(t *testing.T) {
	t.Parallel()

	for name, err := range map[string]error{
		"WithParam":  errMissing.WithParam(paramID, "42"),
		"WithParams": errMissing.WithParams(map[errorz.ParamKey]string{paramID: "42"}),
		"empty":      errMissing.WithParams(nil),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, err, errMissing)
			require.NotErrorIs(t, err, errConflict)

			target, ok := errors.AsType[*errorz.Error](err)
			require.True(t, ok)
			assert.Same(t, errMissing, target)
		})
	}
}

func TestResolveSentinel(t *testing.T) {
	t.Parallel()

	got := errorz.Resolve(errMissing)

	require.NotNil(t, got)
	assert.Equal(t, codeMissing, got.Code)
	assert.Equal(t, kindMissing, got.Kind)
	assert.Equal(t, "thing not found", got.Detail)
	assert.NotNil(t, got.Params)
	assert.Empty(t, got.Params)
}

func TestResolveParams(t *testing.T) {
	t.Parallel()

	got := errorz.Resolve(
		errMissing.WithParams(map[errorz.ParamKey]string{paramID: "42", paramName: "n"}),
	)

	require.NotNil(t, got)
	assert.Equal(t, codeMissing, got.Code)
	assert.Equal(t, map[errorz.ParamKey]string{paramID: "42", paramName: "n"}, got.Params)
}

// nil and empty params both mean "no params", and Params is never nil, so a
// consumer can index or range it without a guard.
func TestResolveWithoutParamsGivesEmptyNonNilMap(t *testing.T) {
	t.Parallel()

	for name, err := range map[string]error{
		"sentinel":   errMissing,
		"nil map":    errMissing.WithParams(nil),
		"empty map":  errMissing.WithParams(map[errorz.ParamKey]string{}),
		"wrapped":    wrap(errMissing),
		"wrapped+nm": wrap(errMissing.WithParams(nil)),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := errorz.Resolve(err)

			require.NotNil(t, got)
			assert.NotNil(t, got.Params)
			assert.Empty(t, got.Params)
		})
	}
}

func TestWithParamsCopiesTheCallersMap(t *testing.T) {
	t.Parallel()

	params := map[errorz.ParamKey]string{paramID: "42"}
	err := errMissing.WithParams(params)
	params[paramID] = "changed"
	params[paramName] = "added"

	assert.Equal(t, map[errorz.ParamKey]string{paramID: "42"}, errorz.Resolve(err).Params)
}

// Each Resolve hands out its own map: one boundary editing params for its
// response does not rewrite what the next boundary sees.
func TestResolvedParamsAreOwnedByTheCaller(t *testing.T) {
	t.Parallel()

	err := errMissing.WithParam(paramID, "42")

	first := errorz.Resolve(err)
	first.Params[paramID] = "changed"
	first.Params[paramName] = "added"

	assert.Equal(t, map[errorz.ParamKey]string{paramID: "42"}, errorz.Resolve(err).Params)
}

func TestResolveNone(t *testing.T) {
	t.Parallel()

	assert.Nil(t, errorz.Resolve(nil))
	assert.Nil(t, errorz.Resolve(errForeign))
	assert.Nil(t, errorz.Resolve(wrap(errForeign)))
	assert.Nil(t, errorz.Resolve(errors.Join(errForeign, errOther)))
}

type joinCase struct {
	err        error
	wantCode   string
	wantParams map[errorz.ParamKey]string
}

func runJoinCases(t *testing.T, cases map[string]joinCase) {
	t.Helper()

	for name, tcase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := errorz.Resolve(tcase.err)

			require.NotNil(t, got)
			assert.Equal(t, tcase.wantCode, got.Code)

			want := tcase.wantParams
			if want == nil {
				want = map[errorz.ParamKey]string{}
			}

			assert.Equal(t, want, got.Params)
		})
	}
}

// Shapes with one public error: wherever it sits, it is found.
func TestResolveThroughWrappers(t *testing.T) {
	t.Parallel()

	runJoinCases(t, map[string]joinCase{
		"wrap":          {err: wrap(errMissing), wantCode: codeMissing},
		"wrap of wrap":  {err: wrap(wrap(errMissing)), wantCode: codeMissing},
		"fmt single %w": {err: fmt.Errorf("ctx: %w", errMissing), wantCode: codeMissing},
		"sentinel, then cause": {
			err:      wrap(errors.Join(errMissing, errForeign)),
			wantCode: codeMissing,
		},
		"cause, then sentinel": {
			err:      wrap(errors.Join(errForeign, errMissing)),
			wantCode: codeMissing,
		},
		"nil branches dropped": {
			err:      errors.Join(nil, errMissing, nil),
			wantCode: codeMissing,
		},
		"wrapped params": {
			err:        wrap(errMissing.WithParam(paramID, "m")),
			wantCode:   codeMissing,
			wantParams: map[errorz.ParamKey]string{paramID: "m"},
		},
		"behind a foreign wrapper in a join": {
			err:      errors.Join(errOther, fmt.Errorf("db: %w", errMissing)),
			wantCode: codeMissing,
		},
	})
}

// The join table: with several public errors in one chain the first one in
// pre-order wins, whatever shape it has. Params never change the outcome;
// they travel with the definition they were attached to.
func TestResolveJoinTable(t *testing.T) {
	t.Parallel()

	missingParams := errMissing.WithParam(paramID, "m")
	conflictParams := errConflict.WithParam(paramID, "c")

	runJoinCases(t, map[string]joinCase{
		"two definitions": {
			err:      errors.Join(errMissing, errConflict),
			wantCode: codeMissing,
		},
		"two definitions, reversed": {
			err:      errors.Join(errConflict, errMissing),
			wantCode: codeConflict,
		},
		// The ordering finding: a params error used to be looked up before
		// any plain definition, so the second branch won here.
		"plain, params": {
			err:      errors.Join(errMissing, conflictParams),
			wantCode: codeMissing,
		},
		"params, plain": {
			err:        errors.Join(missingParams, errConflict),
			wantCode:   codeMissing,
			wantParams: map[errorz.ParamKey]string{paramID: "m"},
		},
		"params, params": {
			err:        errors.Join(conflictParams, missingParams),
			wantCode:   codeConflict,
			wantParams: map[errorz.ParamKey]string{paramID: "c"},
		},
		"wrap(join(plain, wrap(params)))": {
			err:      wrap(errors.Join(errMissing, wrap(conflictParams))),
			wantCode: codeMissing,
		},
		"foreign first, nested join": {
			err:      errors.Join(errForeign, errors.Join(wrap(errConflict), errMissing)),
			wantCode: codeConflict,
		},
		"nested join first branch": {
			err:        errors.Join(errors.Join(errForeign, missingParams), errConflict),
			wantCode:   codeMissing,
			wantParams: map[errorz.ParamKey]string{paramID: "m"},
		},
		"fmt multi %w": {
			err:      fmt.Errorf("%w: %w", errConflict, errMissing),
			wantCode: codeConflict,
		},
	})
}

// Declared at package level, in this order, so the registry holds them in
// this order regardless of test scheduling.
var (
	errRegistryFirst  = errorz.New("registry.first", kindMissing, "first")
	errRegistrySecond = errorz.New("registry.second", kindConflict, "second")
)

func TestRegistryHoldsDefinitionsInDeclarationOrder(t *testing.T) {
	t.Parallel()

	all := errorz.Registry()

	codes := make([]string, 0, len(all))
	for _, def := range all {
		codes = append(codes, def.Code())
	}

	assert.Subset(
		t,
		codes,
		[]string{codeMissing, codeConflict, "registry.first", "registry.second"},
	)
	assert.Less(t, indexOf(t, all, errMissing), indexOf(t, all, errConflict))
	assert.Less(t, indexOf(t, all, errRegistryFirst), indexOf(t, all, errRegistrySecond))
	assert.Less(t, indexOf(t, all, errConflict), indexOf(t, all, errRegistryFirst))
}

func TestRegistryReturnsACopy(t *testing.T) {
	t.Parallel()

	first := errorz.Registry()
	require.NotEmpty(t, first)

	first[0] = nil
	_ = append(first[:0], first[1:]...)

	second := errorz.Registry()
	require.NotEmpty(t, second)
	assert.NotNil(t, second[0])
}

func TestParamsDoNotRegister(t *testing.T) {
	t.Parallel()

	before := len(errorz.Registry())
	_ = errMissing.WithParam(paramID, "x")
	_ = errMissing.WithParams(nil)

	assert.Len(t, errorz.Registry(), before)
}

func indexOf(t *testing.T, all []*errorz.Error, want *errorz.Error) int {
	t.Helper()

	for i, def := range all {
		if def == want {
			return i
		}
	}

	require.FailNow(t, "definition is not in the registry", want.Code())

	return -1
}
