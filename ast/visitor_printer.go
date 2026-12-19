package ast

import "fmt"

type VisitorAstPrinter struct {
}

func (v *VisitorAstPrinter) Print(e Expr) string {
	return ExprAccept(e, v)
}

func (v *VisitorAstPrinter) VisitExprBinary(expr *ExprBinary) string {
	return fmt.Sprintf("(%d %s %s)", expr.operator, ExprAccept(expr.left, v), ExprAccept(expr.right, v))
}

func (v *VisitorAstPrinter) VisitExprGrouping(expr *ExprGrouping) string {
	return fmt.Sprintf("(group %s)", ExprAccept(expr.expr, v))
}

func (v *VisitorAstPrinter) VisitExprLiteral(expr *ExprLiteral) string {
	return fmt.Sprint(expr.value)
}

func (v *VisitorAstPrinter) VisitExprUnary(expr *ExprUnary) string {
	return fmt.Sprintf("(%d %s)", expr.operator, ExprAccept(expr.expr, v))
}
