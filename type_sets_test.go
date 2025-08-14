package _6_15__pzn_go_lang_generic

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

type Age int

type Number interface {
	// Type Approximation
	~int | int8 | int16 | int32 | int64 | float32 | float64
}

func Min[T Number](first, second T) T {
	// INFO: karena ada type sets maka semua data bisa dilakukan operasi sesuai dengan type sets nya

	if first < second {
		return first
	} else {
		return second
	}

}

func TestMin(t *testing.T) {
	assert.Equal(t, 100, Min[int](int(100), int(200)))
	assert.Equal(t, float32(100), Min[float32](float32(200), float32(100)))

	// Type Approximation
	assert.Equal(t, Age(100), Min[Age](Age(100), Age(200)))
}

func TestTypeInference(t *testing.T) {
	assert.Equal(t, 100, Min(int(100), int(200)))
	assert.Equal(t, float32(100), Min(float32(200), float32(100)))

	// Type Approximation
	assert.Equal(t, Age(100), Min(Age(100), Age(200)))
}
