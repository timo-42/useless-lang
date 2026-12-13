// Package core defines resolved programs shared by the frontend and backends.
package core

const (
	IntType = "Int"
	Bool    = "std::bool::Bool"
	True    = Bool + "::True"
	False   = Bool + "::False"
	IntAdd  = "int.add"
	IntSub  = "int.sub"
	IntMul  = "int.mul"
	IntEq   = "int.eq"
	IntLt   = "int.lt"
	Exit    = "Exit"
	Success = "Exit::Success"
	Failure = "Exit::Failure"
)

type Program struct {
	Entry     string
	Types     []Type
	Functions []Function
}

type Type struct {
	Name         string
	Constructors []Constructor
}

type Constructor struct {
	Name   string
	Fields []Field
}

type Field struct{ Name, Type string }
type Parameter struct{ Name, Type string }

type Function struct {
	Name       string
	Parameters []Parameter
	Result     string
	Body       Expr
}

type Expr interface{ expression() }

type Int struct{ Decimal string }
type Prim struct {
	Operation string
	Arguments []Expr
}
type Variable struct{ Name string }
type Call struct {
	Function  string
	Arguments []Expr
}
type Let struct {
	Name        string
	Value, Body Expr
}
type Construct struct {
	Constructor string
	Fields      []Expr
}
type Match struct {
	Subject  Expr
	Branches []Branch
}
type Branch struct {
	Constructor string
	Names       []string
	Body        Expr
}

func (Int) expression()       {}
func (Prim) expression()      {}
func (Variable) expression()  {}
func (Call) expression()      {}
func (Let) expression()       {}
func (Construct) expression() {}
func (Match) expression()     {}
