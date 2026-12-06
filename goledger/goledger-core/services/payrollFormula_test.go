package services

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func evalStr(t *testing.T, src string, vars map[string]decimal.Decimal) string {
	t.Helper()
	v, err := EvalFormula(src, vars)
	assert.NoError(t, err, src)
	return v.String()
}

func TestFormula_ArithmeticAndPrecedence(t *testing.T) {
	assert.Equal(t, "7", evalStr(t, "1+2*3", nil))
	assert.Equal(t, "9", evalStr(t, "(1+2)*3", nil))
	assert.Equal(t, "3", evalStr(t, "-2+5", nil))
	assert.Equal(t, "2.5", evalStr(t, "10/4", nil))
	assert.Equal(t, "0.3", evalStr(t, "0.1+0.2", nil), "exact decimal arithmetic, not binary floating point")
	assert.Equal(t, "-6", evalStr(t, "2 * -3", nil))
	assert.Equal(t, "4", evalStr(t, "10 - 3 - 3", nil), "left associative")
	assert.Equal(t, "2", evalStr(t, "+2", nil))
}

func TestFormula_Variables(t *testing.T) {
	vars := map[string]decimal.Decimal{"base": dec("1000"), "years": dec("5")}
	assert.Equal(t, "100", evalStr(t, "base*0.1", vars))
	assert.Equal(t, "100", evalStr(t, "BASE * 0.1", vars), "names are case-insensitive")
	assert.Equal(t, "1005", evalStr(t, "base + years", vars))
}

func TestFormula_Functions(t *testing.T) {
	assert.Equal(t, "1", evalStr(t, "min(3,1,2)", nil))
	assert.Equal(t, "3", evalStr(t, "max(3,1,2)", nil))
	assert.Equal(t, "3", evalStr(t, "round(2.5)", nil))
	assert.Equal(t, "2", evalStr(t, "floor(2.9)", nil))
	assert.Equal(t, "3", evalStr(t, "ceil(2.1)", nil))
	assert.Equal(t, "4", evalStr(t, "abs(-4)", nil))
	assert.Equal(t, "5000000", evalStr(t, "min(base, 5000000)", map[string]decimal.Decimal{"base": dec("9000000")}), "a ceiling")
}

func TestFormula_IfAndComparisons(t *testing.T) {
	five := map[string]decimal.Decimal{"years": dec("5")}
	four := map[string]decimal.Decimal{"years": dec("4")}
	assert.Equal(t, "1000", evalStr(t, "if(years >= 5, 1000, 0)", five))
	assert.Equal(t, "0", evalStr(t, "if(years >= 5, 1000, 0)", four))
	assert.Equal(t, "5", evalStr(t, "if(1, 5, 1/0)", nil), "only the chosen branch is evaluated")
	for expr, want := range map[string]string{"1<2": "1", "2<1": "0", "2>=2": "1", "2<=1": "0", "3==3": "1", "3!=3": "0", "3!=4": "1"} {
		assert.Equal(t, want, evalStr(t, expr, nil), expr)
	}
}

func TestFormula_Errors(t *testing.T) {
	cases := map[string]error{
		"1+":                      ErrFormulaSyntax,
		"":                        ErrFormulaSyntax,
		"   ":                     ErrFormulaSyntax,
		"(((":                     ErrFormulaSyntax,
		"a b":                     ErrFormulaSyntax,
		"1 = 2":                   ErrFormulaSyntax,
		"1..2":                    ErrFormulaSyntax,
		"min(1)":                  ErrFormulaSyntax,
		"if(1,2)":                 ErrFormulaSyntax,
		"round(1,2)":              ErrFormulaSyntax,
		"1 $ 2":                   ErrFormulaSyntax,
		"foo":                     ErrFormulaVariable,
		"bar(1)":                  ErrFormulaFunction,
		"1/0":                     ErrFormulaDivZero,
		strings.Repeat("1+", 300): ErrFormulaLimit,
		strings.Repeat("(", 50) + "1" + strings.Repeat(")", 50): ErrFormulaLimit,
		strings.Repeat("-", 100) + "1":                         ErrFormulaLimit,
	}
	for src, want := range cases {
		_, err := EvalFormula(src, nil)
		label := src
		if len(label) > 30 {
			label = label[:30]
		}
		assert.ErrorIs(t, err, want, label)
	}
}

func TestFormula_NoWayToCallAnythingElse(t *testing.T) {
	for _, src := range []string{"system(1)", "os.Exit(1)", "base.x", "1; 2", "`x`", "base[0]"} {
		_, err := EvalFormula(src, map[string]decimal.Decimal{"base": dec("1")})
		assert.Error(t, err, src)
	}
}

func TestFormula_VariablesList(t *testing.T) {
	f, err := ParseFormula("max(base, x) + y*base + if(z > 1, 1, 0)")
	assert.NoError(t, err)
	assert.Equal(t, []string{"base", "x", "y", "z"}, f.Variables())
	g, _ := ParseFormula("1+2")
	assert.Empty(t, g.Variables())
}
