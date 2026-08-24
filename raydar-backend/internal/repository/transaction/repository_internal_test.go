package transaction

import (
	"fmt"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
)

func newNextArg() func(any) string {
	var args []any
	return func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
}

func TestBaseCurrencyAmountExpr_EmptyMapFallsBackToRawAmount(t *testing.T) {
	expr := baseCurrencyAmountExpr(nil, newNextArg())
	if strings.Contains(expr, "CASE") {
		t.Errorf("expr = %q, want no CASE for empty rate map (raw amount passthrough)", expr)
	}
}

func TestBaseCurrencyAmountExpr_SameCurrencyIsPassthrough(t *testing.T) {
	rates := map[string]decimal.Decimal{"USD": decimal.NewFromInt(1)}
	expr := baseCurrencyAmountExpr(rates, newNextArg())
	if !strings.Contains(expr, "CASE") || !strings.Contains(expr, "WHEN") {
		t.Errorf("expr = %q, want a CASE/WHEN branch for USD", expr)
	}
}

func TestBaseCurrencyAmountExpr_MissingCurrencyFallsToElseOne(t *testing.T) {
	rates := map[string]decimal.Decimal{"EUR": decimal.NewFromFloat(0.9)}
	expr := baseCurrencyAmountExpr(rates, newNextArg())
	if !strings.Contains(expr, "ELSE 1") {
		t.Errorf("expr = %q, want ELSE 1 for a currency absent from rates", expr)
	}
}
