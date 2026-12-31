package protocol

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// EvalVariables 计算所有变量的有效值（输入值 + 按顺序计算 computed 变量）。
func EvalVariables(vars []Variable, inputs map[string]float64, drift float64) (map[string]float64, []string) {
	vals := make(map[string]float64, len(vars))
	var warnings []string

	for _, v := range vars {
		if v.Type == VarComputed {
			continue
		}
		val, ok := inputs[v.Key]
		if !ok {
			val = v.Default
		}
		if v.DriftTarget {
			val += drift
		}
		vals[v.Key] = val
	}

	for _, v := range vars {
		if v.Type != VarComputed {
			continue
		}
		if strings.TrimSpace(v.Formula) == "" {
			vals[v.Key] = 0
			continue
		}
		res, err := EvalFormula(v.Formula, vals)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("计算变量 %s 公式错误：%v", v.Key, err))
			vals[v.Key] = 0
			continue
		}
		vals[v.Key] = res
	}
	return vals, warnings
}

// EvalFormula 安全解析并计算简单算术表达式。
// 支持：+ - * /、括号、一元负号、变量标识符、round(x[, n])、abs(x)、min(a, b)、max(a, b)。
func EvalFormula(expr string, vars map[string]float64) (float64, error) {
	p := &exprParser{src: expr, vars: vars}
	val, err := p.parseAddSub()
	if err != nil {
		return 0, err
	}
	p.skipSpace()
	if p.pos < len(p.src) {
		return 0, fmt.Errorf("未预期的字符 %q", p.src[p.pos:])
	}
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, fmt.Errorf("计算结果无效")
	}
	return val, nil
}

type exprParser struct {
	src  string
	pos  int
	vars map[string]float64
}

func (p *exprParser) skipSpace() {
	for p.pos < len(p.src) && unicode.IsSpace(rune(p.src[p.pos])) {
		p.pos++
	}
}

func (p *exprParser) peek() byte {
	p.skipSpace()
	if p.pos >= len(p.src) {
		return 0
	}
	return p.src[p.pos]
}

func (p *exprParser) parseAddSub() (float64, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return 0, err
	}
	for {
		ch := p.peek()
		if ch != '+' && ch != '-' {
			break
		}
		p.pos++
		right, err := p.parseMulDiv()
		if err != nil {
			return 0, err
		}
		if ch == '+' {
			left += right
		} else {
			left -= right
		}
	}
	return left, nil
}

func (p *exprParser) parseMulDiv() (float64, error) {
	left, err := p.parseUnary()
	if err != nil {
		return 0, err
	}
	for {
		ch := p.peek()
		if ch != '*' && ch != '/' {
			break
		}
		p.pos++
		right, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if ch == '*' {
			left *= right
		} else {
			if right == 0 {
				return 0, fmt.Errorf("除数不能为 0")
			}
			left /= right
		}
	}
	return left, nil
}

func (p *exprParser) parseUnary() (float64, error) {
	ch := p.peek()
	if ch == '-' {
		p.pos++
		v, err := p.parseUnary()
		return -v, err
	}
	if ch == '+' {
		p.pos++
		return p.parseUnary()
	}
	return p.parsePrimary()
}

func (p *exprParser) parsePrimary() (float64, error) {
	ch := p.peek()
	if ch == 0 {
		return 0, fmt.Errorf("表达式提前结束")
	}
	if ch == '(' {
		p.pos++
		v, err := p.parseAddSub()
		if err != nil {
			return 0, err
		}
		if p.peek() != ')' {
			return 0, fmt.Errorf("缺少右括号")
		}
		p.pos++
		return v, nil
	}
	if (ch >= '0' && ch <= '9') || ch == '.' {
		start := p.pos
		for p.pos < len(p.src) && ((p.src[p.pos] >= '0' && p.src[p.pos] <= '9') || p.src[p.pos] == '.') {
			p.pos++
		}
		return strconv.ParseFloat(p.src[start:p.pos], 64)
	}
	if isIdentStart(ch) {
		start := p.pos
		for p.pos < len(p.src) && isIdentPart(p.src[p.pos]) {
			p.pos++
		}
		name := p.src[start:p.pos]
		if p.peek() == '(' {
			return p.parseCall(name)
		}
		v, ok := p.vars[name]
		if !ok {
			return 0, fmt.Errorf("未知变量 %q", name)
		}
		return v, nil
	}
	return 0, fmt.Errorf("非法字符 %q", ch)
}

func (p *exprParser) parseCall(name string) (float64, error) {
	p.pos++ // skip '('
	var args []float64
	if p.peek() != ')' {
		for {
			arg, err := p.parseAddSub()
			if err != nil {
				return 0, err
			}
			args = append(args, arg)
			if p.peek() == ',' {
				p.pos++
				continue
			}
			break
		}
	}
	if p.peek() != ')' {
		return 0, fmt.Errorf("函数 %s 缺少右括号", name)
	}
	p.pos++

	switch strings.ToLower(name) {
	case "abs":
		if len(args) != 1 {
			return 0, fmt.Errorf("abs 需要 1 个参数")
		}
		return math.Abs(args[0]), nil
	case "min":
		if len(args) != 2 {
			return 0, fmt.Errorf("min 需要 2 个参数")
		}
		return math.Min(args[0], args[1]), nil
	case "max":
		if len(args) != 2 {
			return 0, fmt.Errorf("max 需要 2 个参数")
		}
		return math.Max(args[0], args[1]), nil
	case "round":
		if len(args) < 1 || len(args) > 2 {
			return 0, fmt.Errorf("round 需要 1 或 2 个参数")
		}
		places := 0
		if len(args) == 2 {
			places = int(math.Round(args[1]))
		}
		pow := math.Pow(10, float64(places))
		return math.Round(args[0]*pow) / pow, nil
	default:
		return 0, fmt.Errorf("不支持的函数 %q", name)
	}
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentPart(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}
