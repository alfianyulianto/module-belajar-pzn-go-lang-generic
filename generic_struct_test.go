package _6_15__pzn_go_lang_generic

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

type Data[T any] struct {
	First  T
	Second T
}

func TestData(t *testing.T) {
	data := &Data[string]{
		First:  "Alfian",
		Second: "Yulianto",
	}
	fmt.Println(data)
}

// INFO: Generic Method
func (d *Data[_]) SayHello(name string) string {
	return "Hello " + name
}

func (d *Data[T]) ChaneFirst(first T) T {
	d.First = first
	return first
}

func TestGenericMethod(t *testing.T) {
	data := &Data[string]{
		First:  "Alfian",
		Second: "Yulianto",
	}

	assert.Equal(t, "Budi", data.ChaneFirst("Budi"))
	assert.Equal(t, "Hello Alfian", data.SayHello("Alfian"))
}
