package ast

import (
	"testing"
)

func TestVisitorPrinterVisitLiteral(t *testing.T) {
	expr := ExprLiteral{14.5}
	visitor := &VisitorAstPrinter{}
	want := "14.5"

	got := visitor.Print(&expr)

	if want != got {
		t.Errorf("got {%s} but wanted {%s}", got, want)
	}
}

func TestVisitorPrinterUnaryExpr(t *testing.T) {
	expr := ExprUnary{operator: OperatorMinus, expr: &ExprLiteral{25.101}}
	visitor := &VisitorAstPrinter{}
	want := "(0 25.101)"

	got := visitor.Print(&expr)

	if want != got {
		t.Errorf("got %s but wanted %s", got, want)
	}
}

func TestVisitorPrinterExprBinary(t *testing.T) {
	expr := ExprBinary{operator: OperatorPlus, left: &ExprLiteral{25.101}, right: &ExprLiteral{10}}
	visitor := &VisitorAstPrinter{}
	want := "(1 25.101 10)"

	got := visitor.Print(&expr)

	if want != got {
		t.Errorf("got %s but wanted %s", got, want)
	}
}

func TestVisitorPrinterExprGrouping(t *testing.T) {
	expr := ExprGrouping{&ExprUnary{operator: OperatorMinus, expr: &ExprLiteral{25.101}}}
	visitor := &VisitorAstPrinter{}
	want := "(group (0 25.101))"

	got := visitor.Print(&expr)

	if want != got {
		t.Errorf("got %s but wanted %s", got, want)
	}
}
