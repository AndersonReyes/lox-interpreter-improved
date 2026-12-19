package ast

type Visitor[T any] interface {
	VisitExprBinary(expr *ExprBinary) T
	VisitExprGrouping(expr *ExprGrouping) T
	VisitExprLiteral(expr *ExprLiteral) T
	VisitExprUnary(expr *ExprUnary) T
}
