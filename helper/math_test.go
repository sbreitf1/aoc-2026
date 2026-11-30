package helper

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDigits(t *testing.T) {
	require.Equal(t, 1, Digits(1))
	require.Equal(t, 1, Digits(9))
	require.Equal(t, 2, Digits(10))
	require.Equal(t, 2, Digits(99))
	require.Equal(t, 7, Digits(9999999))
	require.Equal(t, 8, Digits(10000000))
	require.Equal(t, 11, Digits(99999999999))
	require.Equal(t, 12, Digits(100000000000))
}

func TestMod(t *testing.T) {
	require.Equal(t, 0, Mod(7, 1))
	require.Equal(t, 1, Mod(7, 2))
	require.Equal(t, 2, Mod(7, 5))
	require.Equal(t, 0, Mod(13, 13))
	require.Equal(t, 0, Mod(26, 13))
	require.Equal(t, 0, Mod(1313, 13))
	require.Equal(t, 12, Mod(-1, 13))
	require.Equal(t, 12, Mod(-14, 13))
	require.Equal(t, 2, Mod(-232, 13))
	require.Equal(t, 1, Mod(-233, 13))
	require.Equal(t, 0, Mod(-234, 13))
	require.Equal(t, 12, Mod(-235, 13))
	require.Equal(t, 11, Mod(-236, 13))
	require.Equal(t, 37415960, Mod(36367532545875464, 139994646))
}
