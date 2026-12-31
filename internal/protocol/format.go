package protocol

import (
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// BuildFrame 根据有序字段积木和当前变量值生成原始字节帧及告警列表（默认稳定状态为 true）。
func BuildFrame(segments []Segment, vals map[string]float64) ([]byte, []string) {
	return BuildFrameWithState(segments, vals, true)
}

// BuildFrameWithState 根据有序字段积木、变量值及稳定状态生成原始字节帧及告警列表。
func BuildFrameWithState(segments []Segment, vals map[string]float64, stable bool) ([]byte, []string) {
	var out []byte
	var warnings []string

	for i, seg := range segments {
		label := seg.Label
		if label == "" {
			label = fmt.Sprintf("积木 #%d", i+1)
		}
		switch seg.Kind {
		case SegFixed:
			b, err := DecodeBytes(seg.Encoding, seg.Value)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s：%v", label, err))
				continue
			}
			out = append(out, b...)
		case SegScaledInt:
			v := vals[seg.VarKey]
			s, warn := formatScaledInt(seg, v)
			if warn != "" {
				warnings = append(warnings, fmt.Sprintf("%s：%s", label, warn))
			}
			out = append(out, []byte(s)...)
		case SegDecimalText:
			v := vals[seg.VarKey]
			s, warn := formatDecimalText(seg, v)
			if warn != "" {
				warnings = append(warnings, fmt.Sprintf("%s：%s", label, warn))
			}
			out = append(out, []byte(s)...)
		case SegStateText:
			text := seg.TrueValue
			if !stable {
				text = seg.FalseValue
			}
			b, err := ParseEscapedASCII(text)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s：%v", label, err))
				continue
			}
			out = append(out, b...)
		default:
			warnings = append(warnings, fmt.Sprintf("%s：未知积木类型 %q", label, seg.Kind))
		}
	}
	return out, warnings
}

func formatScaledInt(seg Segment, v float64) (string, string) {
	scale := seg.Scale
	if scale == 0 {
		scale = 1
	}
	n := int64(math.Round(v * scale))
	neg := n < 0
	if neg {
		n = -n
	}
	digits := strconv.FormatInt(n, 10)
	padChar := " "
	if seg.Pad == PadZero {
		padChar = "0"
	}

	var warn string
	sign := seg.Sign
	if sign == "" {
		sign = SignNone
	}

	switch sign {
	case SignSpaceMinus, SignPlusMinus:
		signChar := " "
		if sign == SignPlusMinus {
			signChar = "+"
		}
		if neg {
			signChar = "-"
		}
		digitWidth := seg.Width - 1
		if seg.Width > 0 && len(digits) > digitWidth {
			warn = fmt.Sprintf("缩放整数 %s 超出 %d 位宽度（总宽 %d 含符号位）", digits, digitWidth, seg.Width)
		}
		if digitWidth > len(digits) {
			digits = strings.Repeat(padChar, digitWidth-len(digits)) + digits
		}
		return signChar + digits, warn
	default:
		if neg {
			digits = "-" + digits
		}
		if seg.Width > 0 {
			if len(digits) > seg.Width {
				warn = fmt.Sprintf("缩放整数 %s 超出 %d 位宽度", digits, seg.Width)
			} else if len(digits) < seg.Width {
				pad := strings.Repeat(padChar, seg.Width-len(digits))
				if seg.Align == AlignLeft {
					digits += pad
				} else {
					digits = pad + digits
				}
			}
		}
		return digits, warn
	}
}

func formatDecimalText(seg Segment, v float64) (string, string) {
	decimals := seg.Decimals
	if decimals < 0 {
		decimals = 0
	}
	if decimals > 8 {
		decimals = 8
	}
	// 防止 -0.000
	if math.Abs(v) < math.Pow(10, -float64(decimals+1))*5 {
		v = 0
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if seg.Sign == SignPlusMinus && v >= 0 {
		s = "+" + s
	} else if seg.Sign == SignSpaceMinus && v >= 0 {
		s = " " + s
	}
	padChar := " "
	if seg.Pad == PadZero {
		padChar = "0"
	}
	var warn string
	if seg.Width > 0 {
		if len(s) > seg.Width {
			warn = fmt.Sprintf("小数文本 %q 超出 %d 字节宽度", s, seg.Width)
		} else if len(s) < seg.Width {
			pad := strings.Repeat(padChar, seg.Width-len(s))
			if seg.Align == AlignLeft {
				s += pad
			} else if padChar == "0" && strings.HasPrefix(s, "-") {
				s = "-" + pad + s[1:]
			} else {
				s = pad + s
			}
		}
	}
	return s, warn
}

// DecodeBytes 根据编码（ascii 或 hex）将字符串解析为原始字节。
func DecodeBytes(encoding, text string) ([]byte, error) {
	if strings.EqualFold(encoding, "hex") {
		return ParseHex(text)
	}
	return ParseEscapedASCII(text)
}

// ParseHex 解析十六进制字符串（允许空格、逗号、短横线、0x 前缀）。
func ParseHex(text string) ([]byte, error) {
	cleaned := strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "", ",", "", "-", "", "0x", "", "0X", "").Replace(text)
	if cleaned == "" {
		return nil, nil
	}
	if len(cleaned)%2 != 0 {
		return nil, fmt.Errorf("Hex 字符串长度必须为偶数：%q", text)
	}
	return hex.DecodeString(cleaned)
}

// ParseEscapedASCII 解析带常见转义（\xNN、\r、\n、\t、\\）的 ASCII 字符串。
func ParseEscapedASCII(text string) ([]byte, error) {
	var out []byte
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' || i+1 >= len(text) {
			out = append(out, text[i])
			continue
		}
		i++
		switch text[i] {
		case 'r':
			out = append(out, '\r')
		case 'n':
			out = append(out, '\n')
		case 't':
			out = append(out, '\t')
		case '0':
			out = append(out, 0x00)
		case '\\':
			out = append(out, '\\')
		case 'x', 'X':
			if i+2 >= len(text) {
				return nil, fmt.Errorf("不完整的 \\x 转义")
			}
			b, err := hex.DecodeString(text[i+1 : i+3])
			if err != nil {
				return nil, fmt.Errorf("无效的 \\x 转义：%q", text[i+1:i+3])
			}
			out = append(out, b[0])
			i += 2
		default:
			out = append(out, '\\', text[i])
		}
	}
	return out, nil
}

// FormatHex 将字节切片格式化为大写空格分隔的 Hex 字符串。
func FormatHex(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(data)*3 - 1)
	for i, c := range data {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%02X", c)
	}
	return b.String()
}

// FormatReadable 将字节切片格式化为可读文本，显式标注控制字符。
func FormatReadable(data []byte) string {
	var b strings.Builder
	for _, c := range data {
		switch c {
		case 0x02:
			b.WriteString("<STX>")
		case 0x03:
			b.WriteString("<ETX>")
		case 0x04:
			b.WriteString("<EOT>")
		case 0x05:
			b.WriteString("<ENQ>")
		case 0x06:
			b.WriteString("<ACK>")
		case 0x0A:
			b.WriteString("<LF>")
		case 0x0D:
			b.WriteString("<CR>")
		default:
			if c >= 0x20 && c <= 0x7E {
				b.WriteByte(c)
			} else {
				fmt.Fprintf(&b, "<0x%02X>", c)
			}
		}
	}
	return b.String()
}
