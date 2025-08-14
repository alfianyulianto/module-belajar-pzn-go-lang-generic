package _6_15__pzn_go_lang_generic

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func FinMin[T interface{ int | float32 | float64 }](first, second T) T {
	if first < second {
		return first
	} else {
		return second
	}
}

func TestFindMin(t *testing.T) {
	assert.Equal(t, 100, FinMin(100, 200))
	assert.Equal(t, float32(100), FinMin[float32](float32(100), float32(200)))
	assert.Equal(t, float64(100), FinMin[float64](float64(200), float64(100)))
}

// INFO: Generic di type parameter
// INFO: T berisi []E dan E berisi data apapun
func GetFirst[T []E, E any](data T) E {
	first := data[0]
	return first
}

func TestGetFirst(t *testing.T) {
	names := []string{
		"Alfian",
		"Yulianto",
	}
	assert.Equal(t, "Alfian", GetFirst[[]string, string](names))
}
