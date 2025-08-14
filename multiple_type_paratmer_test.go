package _6_15__pzn_go_lang_generic

import (
	"fmt"
	"testing"
)

func MultipleTypeParameter[T1 any, T2 any](param1 T1, param2 T2) (T1, T2) {
	fmt.Println(param1)
	fmt.Println(param2)

	return param1, param2
}

func TestMultipleTypeParameter(t *testing.T) {
	MultipleTypeParameter[string, int]("Alfian", 100)
	MultipleTypeParameter[int, string](100, "Alfian")
}
