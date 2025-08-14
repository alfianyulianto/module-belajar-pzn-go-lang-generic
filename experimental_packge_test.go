package _6_15__pzn_go_lang_generic

import (
	"github.com/stretchr/testify/assert"
	"golang.org/x/exp/constraints"
	"maps"
	"slices"
	"testing"
)

//type Ordered interface {
//	~int | ~int8 | ~int16 | ~int32 | ~int64 |
//		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
//		~float32 | ~float64 |
//		~string
//}

func ExperimentalMin[T constraints.Ordered](first, second T) T {
	if first < second {
		return first
	} else {
		return second
	}
}

func TestExperimentalMin(t *testing.T) {
	assert.Equal(t, 100, ExperimentalMin[int](100, 200))
	assert.Equal(t, "Alfian", ExperimentalMin[string]("Alfian", "Alif"))
}

//INFO :Maps

func TestExperimentalMaps(t *testing.T) {
	first := map[string]string{
		"Name": "Alfian",
	}

	second := map[string]string{
		"Name": "Alfian",
	}

	assert.True(t, maps.Equal(first, second))
}

//INFO: Slices

func TestExperimentalSlice(t *testing.T) {
	first := []string{"Alfian"}
	second := []string{"Alfian"}

	assert.True(t, slices.Equal(first, second))
}
