// Package protocol 实现通用串口设备模拟器的协议数据结构、表达式求值、字段积木编码与应答匹配。
package protocol

// Preset 描述一个完整的串口设备预设。
type Preset struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Builtin     bool           `json:"builtin,omitempty"`
	Serial      SerialConfig   `json:"serial"`
	Variables   []Variable     `json:"variables"`
	Modes       []WorkMode     `json:"modes"`
	Rules       []ResponseRule `json:"rules"`
}

// SerialConfig 定义串口通讯参数。
type SerialConfig struct {
	BaudRate int    `json:"baudRate"`
	DataBits int    `json:"dataBits"`
	Parity   string `json:"parity"`   // none | odd | even | mark | space
	StopBits int    `json:"stopBits"` // 1 | 2
}

// VariableType 定义变量类型。
const (
	VarNumber   = "number"
	VarComputed = "computed"
)

// Variable 定义一个设备变量（可调数值或计算变量）。
type Variable struct {
	Key          string    `json:"key"`
	Label        string    `json:"label"`
	Unit         string    `json:"unit,omitempty"`
	Type         string    `json:"type"` // number | computed
	Default      float64   `json:"default,omitempty"`
	Min          float64   `json:"min,omitempty"`
	Max          float64   `json:"max,omitempty"`
	Step         float64   `json:"step,omitempty"`
	Decimals     int       `json:"decimals,omitempty"`
	Formula      string    `json:"formula,omitempty"`
	QuickValues  []float64 `json:"quickValues,omitempty"`
	Zeroable     bool      `json:"zeroable,omitempty"`
	DriftTarget  bool      `json:"driftTarget,omitempty"`
	AffectsStab  bool      `json:"affectsStability,omitempty"`
}

// ModeKind 定义工作模式类型。
const (
	ModeOff      = "off"      // 不发送
	ModeInterval = "interval" // 定时连续发送
	ModeStable   = "stable"   // 仅稳定状态按间隔发送
	ModePoll     = "poll"     // 指令应答发送
)

// WorkMode 定义设备预设下的一个工作模式及其输出帧积木。
type WorkMode struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Kind        string    `json:"kind"` // off | interval | stable | poll
	IntervalMs  int       `json:"intervalMs,omitempty"`
	Description string    `json:"description,omitempty"`
	Segments    []Segment `json:"segments"`
}

// SegmentKind 定义字段积木类型。
const (
	SegFixed       = "fixed"        // 固定字节（ASCII 或 Hex）
	SegScaledInt   = "scaled_int"   // 缩放整数变量（如净重 ×1000 补零定长）
	SegDecimalText = "decimal_text" // 小数文本变量（如 3 位小数右对齐空格填充）
	SegStateText   = "state_text"   // 状态文本（按当前稳定状态输出真值或假值文本，如 S/U）
)

// 符号位策略。
const (
	SignNone       = "none"
	SignSpaceMinus = "space_minus"
	SignPlusMinus  = "plus_minus"
)

// 填充字符策略。
const (
	PadSpace = "space"
	PadZero  = "zero"
)

// 对齐策略。
const (
	AlignRight = "right"
	AlignLeft  = "left"
)

// Segment 表示输出帧中的一个字段积木。
type Segment struct {
	Label      string  `json:"label,omitempty"`
	Kind       string  `json:"kind"` // fixed | scaled_int | decimal_text | state_text
	Encoding   string  `json:"encoding,omitempty"` // ascii | hex (fixed 使用)
	Value      string  `json:"value,omitempty"`    // fixed 的内容（ASCII 支持 \xNN/\r/\n 或 Hex）
	VarKey     string  `json:"varKey,omitempty"`   // 变量 Key (scaled_int / decimal_text 使用)
	Scale      float64 `json:"scale,omitempty"`    // 缩放系数，默认 1
	Width      int     `json:"width,omitempty"`    // 总宽度（含符号与小数点）
	Decimals   int     `json:"decimals,omitempty"` // 小数位数 (decimal_text 使用)
	Sign       string  `json:"sign,omitempty"`     // none | space_minus | plus_minus
	Pad        string  `json:"pad,omitempty"`      // space | zero
	Align      string  `json:"align,omitempty"`    // right | left
	TrueValue  string  `json:"trueValue,omitempty"`  // state_text 稳定/真值时输出
	FalseValue string  `json:"falseValue,omitempty"` // state_text 波动/假值时输出
}

// MatchKind 定义应答匹配方式。
const (
	MatchExact  = "exact"
	MatchPrefix = "prefix"
)

// ReplyKind 定义应答回复来源。
const (
	ReplyActiveMode = "active_mode" // 回复当前选中工作模式的字段积木
	ReplyFixed      = "fixed"       // 回复固定字节（ASCII 或 Hex）
	ReplyModeID     = "mode"        // 回复指定 modeId 的字段积木
	ReplyNone       = "none"        // 不回发数据（常用于仅切换工作模式的控制指令）
)

// ResponseRule 定义一条指令应答规则。
type ResponseRule struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Enabled      bool   `json:"enabled"`
	OnlyPollMode bool   `json:"onlyPollMode,omitempty"`
	MatchKind    string `json:"matchKind"`              // exact | prefix
	Encoding     string `json:"encoding"`               // ascii | hex
	Pattern      string `json:"pattern"`                // 匹配字节
	IgnoreCRLF   bool   `json:"ignoreCRLF"`             // 忽略末尾 CR/LF
	SwitchModeID string `json:"switchModeId,omitempty"` // 命中后切换到的工作模式 ID（可选）
	ReplyKind    string `json:"replyKind"`              // active_mode | fixed | mode | none
	ReplyEnc     string `json:"replyEnc,omitempty"`
	ReplyValue   string `json:"replyValue,omitempty"`
	ReplyModeID  string `json:"replyModeId,omitempty"`
	Note         string `json:"note,omitempty"`
}

// ModeByID 按 ID 查找工作模式。
func (p *Preset) ModeByID(id string) *WorkMode {
	if p == nil {
		return nil
	}
	for i := range p.Modes {
		if p.Modes[i].ID == id {
			return &p.Modes[i]
		}
	}
	if len(p.Modes) > 0 {
		return &p.Modes[0]
	}
	return nil
}

// Clone 深拷贝预设对象，避免编辑时污染原数据。
func (p Preset) Clone() Preset {
	out := p
	if p.Variables != nil {
		out.Variables = make([]Variable, len(p.Variables))
		for i, v := range p.Variables {
			vc := v
			if v.QuickValues != nil {
				vc.QuickValues = append([]float64(nil), v.QuickValues...)
			}
			out.Variables[i] = vc
		}
	}
	if p.Modes != nil {
		out.Modes = make([]WorkMode, len(p.Modes))
		for i, m := range p.Modes {
			mc := m
			if m.Segments != nil {
				mc.Segments = append([]Segment(nil), m.Segments...)
			}
			out.Modes[i] = mc
		}
	}
	if p.Rules != nil {
		out.Rules = append([]ResponseRule(nil), p.Rules...)
	}
	return out
}
