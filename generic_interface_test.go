package _6_15__pzn_go_lang_generic

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

type GetterSetter[T any] interface {
	GetValue() T
	SetValue(value T)
}

// INFO: jika ingin menggunakan ChangeValue kita harus menggunakan Struct yang compatible dengan interface GetterSetter
func ChangeValue[T any](param GetterSetter[T], value T) T {
	param.SetValue(value)
	return param.GetValue()
}

type MyData[T any] struct {
	Value T
}

func (m *MyData[T]) GetValue() T {
	return m.Value
}

func (m *MyData[T]) SetValue(value T) {
	m.Value = value
}

func TestGenericInterface(t *testing.T) {
	data := &MyData[string]{
		Value: "Alfian",
	}

	//assert.Equal(t, 100, ChangeValue[int](data, 100)) // error : karana struct type parameter string sedangkan interface type parameter int

	assert.Equal(t, "Budi", ChangeValue(data, "Budi"))
	assert.Equal(t, "Budi", data.Value)
}
