package _6_15__pzn_go_lang_generic

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

// INFO: interface Employee compatible dengan interface Manager dan VicePresident serta struct MyManager dan MyVicePresident
type Employee interface {
	GetName() string
}

// INFO: katika kita membuat sebuah function Generic dengan Constraint sebuah interface, artinya kita bisa memasukan apapun selama compatible (turunan / implementasi) dengan interface Emplotye
func GetName[T Employee](parameter T) string {
	return parameter.GetName()
}

type Manager interface {
	GetName() string
	GetManagerName() string
}

type MyManager struct {
	Name string
}

// INFO: method GetName() compatible dengan interface Employee dan MyManager
func (m *MyManager) GetName() string {
	return "Mr. Manager " + m.Name
}

func (m *MyManager) GetManagerName() string {
	return "Mr. Manager " + m.Name
}

type VicePresindent interface {
	GetName() string
	GetVicePresidentName() string
}

type MyVidePresident struct {
	Name string
}

// INFO: method GetName() compatible dengan interface Employee dan VicePresident
func (m *MyVidePresident) GetName() string {
	return "Mr. President " + m.Name
}

func (m *MyVidePresident) GetVicePresidentName() string {
	return "Mr. President " + m.Name
}

func TestGetName(t *testing.T) {
	assert.Equal(t, "Mr. Manager Alfian", GetName[Manager](&MyManager{Name: "Alfian"}))
	assert.Equal(t, "Mr. President Alfian", GetName[VicePresindent](&MyVidePresident{Name: "Alfian"}))

	//assert.Equal(t, "Mr. President Alfian", GetName[Manager](&MyVidePresident{Name: "Alfian"})) // error karena MyVidePresident bukan struct Manager
}
