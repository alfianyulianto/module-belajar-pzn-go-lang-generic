package _6_15__pzn_go_lang_generic

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

// INFO: function generic tidak dapat dibandingkan
// func IsSame[T any](value1, value2 T) bool {

// INFO: untuk membandingkan menggunakan comparable
func IsSame[T comparable](value1, value2 T) bool {
	if value1 == value2 {
		return true
	} else {
		return false
	}
}

func TestIsSame(t *testing.T) {
	assert.Equal(t, true, IsSame[string]("Alfian", "Alfian"))
	assert.Equal(t, true, IsSame[int](100, 100))
}
