package _6_15__pzn_go_lang_generic

import (
	"fmt"
	"testing"
)

// INFO: ini type declaration dalam bentu generic
type Bag[T any] []T

func PrintBag[E any](bag Bag[E]) {
	for _, value := range bag {
		fmt.Println(value)
	}
}

func TestBagString(t *testing.T) {
	names := Bag[string]{"Alfian", "Yulianto"}
	PrintBag(names)
}

func TestBagInt(t *testing.T) {
	numbers := Bag[int]{100, 200}
	PrintBag(numbers)
}
