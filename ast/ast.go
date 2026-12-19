package ast

import "fmt"

type Operator = int8

const (
	OperatorMinus Operator = iota
	OperatorPlus  Operator = iota
)

type Expr interface {
	Type() string
}

type ExprBinary struct {
	left     Expr
	right    Expr
	operator Operator
}

func (*ExprBinary) Type() string {
	return "ExprBinary"
}

type ExprGrouping struct {
	expr Expr
}

func (*ExprGrouping) Type() string {
	return "ExprGrouping"
}

type ExprLiteral struct {
	value any
}

func (*ExprLiteral) Type() string {
	return "ExprLiteral"
}

type ExprUnary struct {
	operator Operator
	expr     Expr
}

func (*ExprUnary) Type() string {
	return "ExprUnary"
}

func ExprAccept[T any](expr Expr, visitor Visitor[T]) T {
	switch e := expr.(type) {
	case *ExprBinary:
		return visitor.VisitExprBinary(e)
	case *ExprGrouping:
		return visitor.VisitExprGrouping(e)
	case *ExprLiteral:
		return visitor.VisitExprLiteral(e)
	case *ExprUnary:
		return visitor.VisitExprUnary(e)
	default:
		panic(fmt.Sprintf("Unknown expr type %s(%+v)", expr.Type(), expr))
	}
}
