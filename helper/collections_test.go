package helper

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetReversedSlice(t *testing.T) {
	t.Run("Ints0", func(t *testing.T) {
		in := []int{}
		require.Equal(t, []int{}, GetReversedSlice(in))
		require.Equal(t, []int{}, in)
	})
	t.Run("Ints1", func(t *testing.T) {
		in := []int{1}
		require.Equal(t, []int{1}, GetReversedSlice(in))
		require.Equal(t, []int{1}, in)
	})
	t.Run("Ints5", func(t *testing.T) {
		in := []int{1, 2, 3, 4, 5}
		require.Equal(t, []int{5, 4, 3, 2, 1}, GetReversedSlice(in))
		require.Equal(t, []int{1, 2, 3, 4, 5}, in)
	})
	t.Run("Ints6", func(t *testing.T) {
		in := []int{1, 2, 3, 4, 5, 6}
		require.Equal(t, []int{6, 5, 4, 3, 2, 1}, GetReversedSlice(in))
		require.Equal(t, []int{1, 2, 3, 4, 5, 6}, in)
	})
	t.Run("Strings4", func(t *testing.T) {
		in := []string{"foo", "yolo", "bar", "öäü"}
		require.Equal(t, []string{"öäü", "bar", "yolo", "foo"}, GetReversedSlice(in))
		require.Equal(t, []string{"foo", "yolo", "bar", "öäü"}, in)
	})
}

func TestReverseSlice(t *testing.T) {
	t.Run("Ints0", func(t *testing.T) {
		in := []int{}
		ReverseSlice(in)
		require.Equal(t, []int{}, in)
	})
	t.Run("Ints1", func(t *testing.T) {
		in := []int{1}
		ReverseSlice(in)
		require.Equal(t, []int{1}, in)
	})
	t.Run("Ints5", func(t *testing.T) {
		in := []int{1, 2, 3, 4, 5}
		ReverseSlice(in)
		require.Equal(t, []int{5, 4, 3, 2, 1}, in)
	})
	t.Run("Ints6", func(t *testing.T) {
		in := []int{1, 2, 3, 4, 5, 6}
		ReverseSlice(in)
		require.Equal(t, []int{6, 5, 4, 3, 2, 1}, in)
	})
	t.Run("Strings4", func(t *testing.T) {
		in := []string{"foo", "yolo", "bar", "öäü"}
		ReverseSlice(in)
		require.Equal(t, []string{"öäü", "bar", "yolo", "foo"}, in)
	})
}

func TestReverseString(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		require.Equal(t, "", ReverseString(""))
	})
	t.Run("OneChar", func(t *testing.T) {
		require.Equal(t, "a", ReverseString("a"))
	})
	t.Run("ManyChars", func(t *testing.T) {
		require.Equal(t, "hjs#üä4jh", ReverseString("hj4äü#sjh"))
	})
}

func TestRemoveIndex(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		require.Panics(t, func() { RemoveIndex([]int{}, 0) })
	})
	t.Run("ThenEmpty", func(t *testing.T) {
		require.Equal(t, []int{}, RemoveIndex([]int{1}, 0))
	})
	t.Run("FirstElement", func(t *testing.T) {
		require.Equal(t, []int{2, 3, 4}, RemoveIndex([]int{1, 2, 3, 4}, 0))
	})
	t.Run("LastElement", func(t *testing.T) {
		require.Equal(t, []int{1, 2, 3}, RemoveIndex([]int{1, 2, 3, 4}, 3))
	})
	t.Run("MidElement", func(t *testing.T) {
		require.Equal(t, []int{1, 2, 4}, RemoveIndex([]int{1, 2, 3, 4}, 2))
	})
	t.Run("Negative", func(t *testing.T) {
		require.Panics(t, func() { RemoveIndex([]int{1, 2, 3, 4}, -1) })
	})
	t.Run("OutOfBounds", func(t *testing.T) {
		require.Panics(t, func() { RemoveIndex([]int{1, 2, 3, 4}, 4) })
	})
	t.Run("UnchangedInput", func(t *testing.T) {
		original := []int{1, 2, 3, 4}
		require.Equal(t, []int{2, 3, 4}, RemoveIndex(original, 0))
		require.Equal(t, []int{1, 2, 3, 4}, original)
		require.Equal(t, []int{1, 3, 4}, RemoveIndex(original, 1))
		require.Equal(t, []int{1, 2, 3, 4}, original)
		require.Equal(t, []int{1, 2, 4}, RemoveIndex(original, 2))
		require.Equal(t, []int{1, 2, 3, 4}, original)
		require.Equal(t, []int{1, 2, 3}, RemoveIndex(original, 3))
		require.Equal(t, []int{1, 2, 3, 4}, original)
	})
}

func TestGetUniqueValues(t *testing.T) {
	require.Equal(t, []int{}, GetUniqueValues([]int{}))
	require.Equal(t, []int{7}, GetUniqueValues([]int{7}))
	require.Equal(t, []int{7, 8, 3}, GetUniqueValues([]int{7, 8, 7, 3}))
	require.Equal(t, []string{"foo", "bar"}, GetUniqueValues([]string{"foo", "foo", "bar", "foo", "bar"}))
}

func TestGetAllPermutations(t *testing.T) {
	t.Run("Nil", func(t *testing.T) {
		permutations := GetAllPermutations[int](nil)
		require.Nil(t, permutations)
	})
	t.Run("Empty", func(t *testing.T) {
		permutations := GetAllPermutations([]int{})
		require.Empty(t, permutations)
	})
	t.Run("One", func(t *testing.T) {
		permutations := GetAllPermutations([]int{42})
		require.Len(t, permutations, 1)
		require.Contains(t, permutations, []int{42})
	})
	t.Run("Two", func(t *testing.T) {
		permutations := GetAllPermutations([]int{42, 1337})
		require.Len(t, permutations, 2)
		require.Contains(t, permutations, []int{42, 1337})
		require.Contains(t, permutations, []int{1337, 42})
	})
	t.Run("Three", func(t *testing.T) {
		permutations := GetAllPermutations([]string{"42", "foo", "1337"})
		require.Len(t, permutations, 6)
		require.Contains(t, permutations, []string{"42", "foo", "1337"})
		require.Contains(t, permutations, []string{"42", "1337", "foo"})
		require.Contains(t, permutations, []string{"foo", "42", "1337"})
		require.Contains(t, permutations, []string{"foo", "1337", "42"})
		require.Contains(t, permutations, []string{"1337", "42", "foo"})
		require.Contains(t, permutations, []string{"1337", "foo", "42"})
	})
}

func TestIteratePermutations(t *testing.T) {
	testCases := []struct {
		ExpectedUniqueCount int
		Array               []string
	}{
		{ExpectedUniqueCount: 0, Array: nil},
		{ExpectedUniqueCount: 0, Array: []string{}},
		{ExpectedUniqueCount: 1, Array: []string{"foobar"}},
		{ExpectedUniqueCount: 2, Array: []string{"foo", "bar"}},
		{ExpectedUniqueCount: 6, Array: []string{"foo", "bar", "42"}},
		{ExpectedUniqueCount: 720, Array: []string{"one", "two", "three", "four", "five", "six"}},
		//{ExpectedUniqueCount: 3628800, Array: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}},
	}

	for i, testCase := range testCases {
		t.Run(fmt.Sprintf("TestCase%d", i), func(t *testing.T) {
			var callCount int
			perms := make(map[string]bool)
			IteratePermutations(testCase.Array, func(arr []string) {
				callCount++
				perms[strings.Join(arr, "|")] = true
			})
			require.Equal(t, testCase.ExpectedUniqueCount, callCount)
			require.Len(t, perms, testCase.ExpectedUniqueCount)
		})
	}
}
