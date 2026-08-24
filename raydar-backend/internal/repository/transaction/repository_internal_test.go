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
	expr := baseCurrencyAmountExpr(ConversionRates{}, newNextArg())
	if strings.Contains(expr, "CASE") {
		t.Errorf("expr = %q, want no CASE for empty rate map (raw amount passthrough)", expr)
	}
}

func TestBaseCurrencyAmountExpr_SameCurrencyIsPassthrough(t *testing.T) {
	conv := ConversionRates{Rates: map[string]decimal.Decimal{"USD": decimal.NewFromInt(1)}, DecimalPlaces: 2}
	expr := baseCurrencyAmountExpr(conv, newNextArg())
	if !strings.Contains(expr, "CASE") || !strings.Contains(expr, "WHEN") {
		t.Errorf("expr = %q, want a CASE/WHEN branch for USD", expr)
	}
}

func TestBaseCurrencyAmountExpr_MissingCurrencyFallsToElseOne(t *testing.T) {
	conv := ConversionRates{Rates: map[string]decimal.Decimal{"EUR": decimal.NewFromFloat(0.9)}, DecimalPlaces: 2}
	expr := baseCurrencyAmountExpr(conv, newNextArg())
	if !strings.Contains(expr, "ELSE 1") {
		t.Errorf("expr = %q, want ELSE 1 for a currency absent from rates", expr)
	}
}

func TestBaseCurrencyAmountExpr_RoundsWhenRatesPresent(t *testing.T) {
	conv := ConversionRates{Rates: map[string]decimal.Decimal{"EUR": decimal.NewFromFloat(0.9)}, DecimalPlaces: 2}
	expr := baseCurrencyAmountExpr(conv, newNextArg())
	if !strings.HasPrefix(expr, "ROUND(") {
		t.Errorf("expr = %q, want ROUND(...) wrapper when rates are present", expr)
	}
}

func TestBaseCurrencyAmountExpr_RatePlaceholderIsCast(t *testing.T) {
	conv := ConversionRates{Rates: map[string]decimal.Decimal{"EUR": decimal.NewFromFloat(0.9)}, DecimalPlaces: 2}
	expr := baseCurrencyAmountExpr(conv, newNextArg())
	if !strings.Contains(expr, "THEN $2::numeric") {
		t.Errorf("expr = %q, want the rate placeholder cast to ::numeric", expr)
	}
}
