package errorz_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gokern/errorz"
)

func TestCutLeavesAShortValueAlone(t *testing.T) {
	t.Parallel()

	assert.Empty(t, errorz.Cut("", 8))
	assert.Equal(t, "12345678", errorz.Cut("12345678", 8))
	assert.Equal(t, "é", errorz.Cut("é", 2))
}

func TestCutMarksTheCut(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "12345678"+errorz.CutMarker, errorz.Cut("123456789", 8))
}

// Two-byte runes stage the cut: a byte-exact slice at an odd limit would
// split one.
func TestCutNeverSplitsARune(t *testing.T) {
	t.Parallel()

	value := "id " + strings.Repeat("é", 400)

	for limit := range 20 {
		got := errorz.Cut(value, limit)

		require.True(t, utf8.ValidString(got), "limit %d: %q", limit, got)
		require.LessOrEqual(t, len(got), limit+len(errorz.CutMarker))
		require.True(t, strings.HasSuffix(got, errorz.CutMarker))
	}

	assert.Equal(t, "id é"+errorz.CutMarker, errorz.Cut(value, 5))
	assert.Equal(t, "id "+errorz.CutMarker, errorz.Cut(value, 4))
}

// A value that is continuation bytes all the way down has no rune start to
// step back to: the cut lands on the first byte.
func TestCutOfContinuationBytesIsJustTheMarker(t *testing.T) {
	t.Parallel()

	assert.Equal(t, errorz.CutMarker, errorz.Cut(strings.Repeat("\x80", 600), 512))
}

func TestCutNegativeLimitCountsAsZero(t *testing.T) {
	t.Parallel()

	assert.Equal(t, errorz.CutMarker, errorz.Cut("abc", -1))
	assert.Equal(t, errorz.CutMarker, errorz.Cut("abc", 0))
	assert.Empty(t, errorz.Cut("", -1))
}
