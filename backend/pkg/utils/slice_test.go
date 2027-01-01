package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFilterBlacklist(t *testing.T) {
	assert.Equal(t, []string{"a", "c"}, FilterBlacklist([]string{"a", "b", "c", "b"}, []string{"b"}))
	assert.Equal(t, []string{"a", "b"}, FilterBlacklist([]string{"a", "b"}, nil))
	assert.Empty(t, FilterBlacklist([]string{"a", "b"}, []string{"a", "b"}))
	assert.Empty(t, FilterBlacklist([]string{}, []string{"a"}))
}

func TestNumberSliceToString(t *testing.T) {
	assert.Equal(t, "1,2,3", NumberSliceToString([]int64{1, 2, 3}))
	assert.Equal(t, "", NumberSliceToString(nil))
	assert.Equal(t, "-5,0,42", NumberSliceToString([]int64{-5, 0, 42}))
}
