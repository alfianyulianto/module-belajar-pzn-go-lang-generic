package _6_15__pzn_go_lang_generic

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

// func Length[T interface{}]() {
func Length[T any](param T) T {
	fmt.Println(param)
	return param
}

func TestLength(t *testing.T) {
	var result string = Length[string]("Alfian")
	assert.Equal(t, "Alfian", result)

	var resultNumber = Length[int](100)
	assert.Equal(t, 100, resultNumber)
}

// INFO: Jika tidak menggunakan Generic
func LengthGeneral(param interface{}) any {
	fmt.Println(param)
	return param
}

func TestLengthGeneral(t *testing.T) {
	//INFO: kita harus konveris dulu menjadi string
	var resultString string = string(Length("Alfian"))
	assert.Equal(t, "Alfian", resultString)

}
