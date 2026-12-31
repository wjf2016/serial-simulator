// Package preset 管理设备预设的内置默认项及 %AppData% 持久化存储。
package preset

import "serial-simulator/internal/protocol"

// DahuaPresetID 为内置大华 ACS-30AB 预设的固定 ID。
const DahuaPresetID = "dahua-acs-30ab"

// YintuoPresetID 为内置映拓 QY-A126 预设的固定 ID。
const YintuoPresetID = "yintuo-qy-a126"

// GenericPresetID 为内置通用串口调试预设的固定 ID。
const GenericPresetID = "generic-ascii-device"

// BuiltinPresets 返回所有内置预设的深拷贝列表。
func BuiltinPresets() []protocol.Preset {
	return []protocol.Preset{
		newDahuaACS30AB(),
		newYintuoQYA126(),
		newGenericDevice(),
	}
}

func newDahuaACS30AB() protocol.Preset {
	return protocol.Preset{
		ID:          DahuaPresetID,
		Name:        "大华 ACS-30AB",
		Description: "上海大华 ACS-30AB 电子计价秤（实测 9600/8N1，含 232-0/1/2/3 四种模式，帧尾 0A 0D）",
		Builtin:     true,
		Serial: protocol.SerialConfig{
			BaudRate: 9600,
			DataBits: 8,
			Parity:   "none",
			StopBits: 1,
		},
		Variables: []protocol.Variable{
			{
				Key:         "weight",
				Label:       "净重",
				Unit:        "kg",
				Type:        protocol.VarNumber,
				Default:     0.200,
				Min:         -9.999,
				Max:         9.999,
				Step:        0.01,
				Decimals:    3,
				QuickValues: []float64{0, 0.200, 1.020, 5.500},
				Zeroable:    true,
				DriftTarget: true,
				AffectsStab: true,
			},
			{
				Key:         "unitPrice",
				Label:       "单价",
				Unit:        "元/kg",
				Type:        protocol.VarNumber,
				Default:     2.00,
				Min:         0,
				Max:         999.99,
				Step:        0.50,
				Decimals:    2,
				QuickValues: []float64{0, 2.00, 12.50, 98.00},
			},
			{
				Key:      "totalPrice",
				Label:    "总价",
				Unit:     "元",
				Type:     protocol.VarComputed,
				Decimals: 2,
				Formula:  "max(0, round(weight * unitPrice, 2))",
			},
		},
		Modes: []protocol.WorkMode{
			{
				ID:          "232-0",
				Name:        "232-0 不发送",
				Kind:        protocol.ModeOff,
				Description: "串口无主动数据输出",
				Segments:    []protocol.Segment{},
			},
			{
				ID:          "232-1",
				Name:        "232-1 连续发送",
				Kind:        protocol.ModeInterval,
				IntervalMs:  417, // 约 2.4 帧/秒
				Description: "约 2.4 帧/秒持续推送 22 字节全量帧（净重+单价+总价+0A0D）",
				Segments: []protocol.Segment{
					{
						Label:  "净重 (5B)",
						Kind:   protocol.SegScaledInt,
						VarKey: "weight",
						Scale:  1000,
						Width:  5,
						Sign:   protocol.SignSpaceMinus,
						Pad:    protocol.PadZero,
					},
					{
						Label:    "间隔 (2 空格)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "20 20",
					},
					{
						Label:  "单价 (5B)",
						Kind:   protocol.SegScaledInt,
						VarKey: "unitPrice",
						Scale:  100,
						Width:  5,
						Sign:   protocol.SignNone,
						Pad:    protocol.PadSpace,
						Align:  protocol.AlignRight,
					},
					{
						Label:    "间隔 (2 空格)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "20 20",
					},
					{
						Label:  "总价 (6B)",
						Kind:   protocol.SegScaledInt,
						VarKey: "totalPrice",
						Scale:  100,
						Width:  6,
						Sign:   protocol.SignNone,
						Pad:    protocol.PadSpace,
						Align:  protocol.AlignRight,
					},
					{
						Label:    "帧尾 (LF CR)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "0A 0D",
					},
				},
			},
			{
				ID:          "232-2",
				Name:        "232-2 稳定发送",
				Kind:        protocol.ModeStable,
				IntervalMs:  417, // 稳定时约 2.4 帧/秒
				Description: "重量稳定后推送 7 字节净重帧（仅净重+0A0D）",
				Segments: []protocol.Segment{
					{
						Label:  "净重 (5B)",
						Kind:   protocol.SegScaledInt,
						VarKey: "weight",
						Scale:  1000,
						Width:  5,
						Sign:   protocol.SignSpaceMinus,
						Pad:    protocol.PadZero,
					},
					{
						Label:    "帧尾 (LF CR)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "0A 0D",
					},
				},
			},
			{
				ID:          "232-3",
				Name:        "232-3 应答发送",
				Kind:        protocol.ModePoll,
				Description: "收到大写 P（0x50，可带尾部 CR/LF）后回复 11 字节净重帧",
				Segments: []protocol.Segment{
					{
						Label:    "帧头 (STX)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "02",
					},
					{
						Label:    "净重小数 (7B)",
						Kind:     protocol.SegDecimalText,
						VarKey:   "weight",
						Width:    7,
						Decimals: 3,
						Sign:     protocol.SignNone,
						Pad:      protocol.PadSpace,
						Align:    protocol.AlignRight,
					},
					{
						Label:    "单位后缀 ( KG)",
						Kind:     protocol.SegFixed,
						Encoding: "ascii",
						Value:    " KG",
					},
				},
			},
		},
		Rules: []protocol.ResponseRule{
			{
				ID:           "dahua-query-p",
				Name:         "查询净重 (P)",
				Enabled:      true,
				OnlyPollMode: true,
				MatchKind:    protocol.MatchExact,
				Encoding:     "ascii",
				Pattern:      "P",
				IgnoreCRLF:   true,
				ReplyKind:    protocol.ReplyModeID,
				ReplyModeID:  "232-3",
				Note:         "实测仅大写 P 与 P+CRLF 有响应，p/W/R/ENQ/? 无响应",
			},
		},
	}
}

func newYintuoQYA126() protocol.Preset {
	return protocol.Preset{
		ID:          YintuoPresetID,
		Name:        "映拓 QY-A126",
		Description: "ENTOAM 映拓 QY-A126 电子秤（6kg/15kg，9600/8N1，支持 S/U 状态位、kga/kgg 后缀与 <PB>/<AL> 指令切换）",
		Builtin:     true,
		Serial: protocol.SerialConfig{
			BaudRate: 9600,
			DataBits: 8,
			Parity:   "none",
			StopBits: 1,
		},
		Variables: []protocol.Variable{
			{
				Key:         "weight",
				Label:       "重量",
				Unit:        "kg",
				Type:        protocol.VarNumber,
				Default:     0.240,
				Min:         0,
				Max:         15.000,
				Step:        0.002,
				Decimals:    3,
				QuickValues: []float64{0, 0.240, 1.500, 6.000},
				Zeroable:    true,
				DriftTarget: true,
				AffectsStab: true,
			},
		},
		Modes: []protocol.WorkMode{
			{
				ID:          "active-net",
				Name:        "主动发送-净重 (kga)",
				Kind:        protocol.ModeInterval,
				IntervalMs:  400,
				Description: "连续推送 [S|U]  00.240kga\\r\\n，S=稳定 / U=波动中",
				Segments: []protocol.Segment{
					{
						Label:      "状态位 (S/U)",
						Kind:       protocol.SegStateText,
						TrueValue:  "S",
						FalseValue: "U",
					},
					{
						Label:    "间隔 (2 空格)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "20 20",
					},
					{
						Label:    "重量小数 (6B)",
						Kind:     protocol.SegDecimalText,
						VarKey:   "weight",
						Width:    6,
						Decimals: 3,
						Sign:     protocol.SignNone,
						Pad:      protocol.PadZero,
						Align:    protocol.AlignRight,
					},
					{
						Label:    "单位后缀 (kga)",
						Kind:     protocol.SegFixed,
						Encoding: "ascii",
						Value:    "kga",
					},
					{
						Label:    "帧尾 (CR LF)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "0D 0A",
					},
				},
			},
			{
				ID:          "active-gross",
				Name:        "主动发送-毛重 (kgg)",
				Kind:        protocol.ModeInterval,
				IntervalMs:  400,
				Description: "连续推送 [S|U]  00.240kgg\\r\\n，S=稳定 / U=波动中",
				Segments: []protocol.Segment{
					{
						Label:      "状态位 (S/U)",
						Kind:       protocol.SegStateText,
						TrueValue:  "S",
						FalseValue: "U",
					},
					{
						Label:    "间隔 (2 空格)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "20 20",
					},
					{
						Label:    "重量小数 (6B)",
						Kind:     protocol.SegDecimalText,
						VarKey:   "weight",
						Width:    6,
						Decimals: 3,
						Sign:     protocol.SignNone,
						Pad:      protocol.PadZero,
						Align:    protocol.AlignRight,
					},
					{
						Label:    "单位后缀 (kgg)",
						Kind:     protocol.SegFixed,
						Encoding: "ascii",
						Value:    "kgg",
					},
					{
						Label:    "帧尾 (CR LF)",
						Kind:     protocol.SegFixed,
						Encoding: "hex",
						Value:    "0D 0A",
					},
				},
			},
			{
				ID:          "passive",
				Name:        "被动通讯 (<AL>)",
				Kind:        protocol.ModeOff,
				Description: "停止主动发送；收到 <PB>+TAB+LF 自动恢复主动发送（被动查询指令协议暂未定义）",
				Segments:    []protocol.Segment{},
			},
		},
		Rules: []protocol.ResponseRule{
			{
				ID:           "yintuo-open-active",
				Name:         "打开主动通讯 (<PB>)",
				Enabled:      true,
				MatchKind:    protocol.MatchExact,
				Encoding:     "hex",
				Pattern:      "3C 50 42 3E 09 0A",
				IgnoreCRLF:   false,
				SwitchModeID: "active-net",
				ReplyKind:    protocol.ReplyNone,
				Note:         "收到 <PB>+TAB+LF 切换为主动发送（净重 kga）",
			},
			{
				ID:           "yintuo-open-passive",
				Name:         "打开被动通讯 (<AL>)",
				Enabled:      true,
				MatchKind:    protocol.MatchExact,
				Encoding:     "hex",
				Pattern:      "3C 41 4C 3E 09 0A",
				IgnoreCRLF:   false,
				SwitchModeID: "passive",
				ReplyKind:    protocol.ReplyNone,
				Note:         "收到 <AL>+TAB+LF 停止主动发送",
			},
		},
	}
}

func newGenericDevice() protocol.Preset {
	return protocol.Preset{
		ID:          GenericPresetID,
		Name:        "通用串口设备示例",
		Description: "通用的数值 + 应答示例预设，可直接复制改造用于温湿度计、仪表等其他串口设备",
		Builtin:     true,
		Serial: protocol.SerialConfig{
			BaudRate: 9600,
			DataBits: 8,
			Parity:   "none",
			StopBits: 1,
		},
		Variables: []protocol.Variable{
			{
				Key:         "value",
				Label:       "读数",
				Unit:        "",
				Type:        protocol.VarNumber,
				Default:     25.60,
				Min:         -1000,
				Max:         10000,
				Step:        0.1,
				Decimals:    2,
				QuickValues: []float64{0, 25.6, 50.0, 100.0},
				Zeroable:    true,
			},
		},
		Modes: []protocol.WorkMode{
			{
				ID:          "continuous",
				Name:        "定时上报",
				Kind:        protocol.ModeInterval,
				IntervalMs:  1000,
				Description: "每秒上报一次 VAL=<读数>\\r\\n",
				Segments: []protocol.Segment{
					{Label: "前缀", Kind: protocol.SegFixed, Encoding: "ascii", Value: "VAL="},
					{Label: "读数", Kind: protocol.SegDecimalText, VarKey: "value", Width: 0, Decimals: 2, Align: protocol.AlignRight, Pad: protocol.PadSpace},
					{Label: "帧尾 (CR LF)", Kind: protocol.SegFixed, Encoding: "hex", Value: "0D 0A"},
				},
			},
			{
				ID:          "poll",
				Name:        "问答模式",
				Kind:        protocol.ModePoll,
				Description: "收到 READ 回发当前读数",
				Segments: []protocol.Segment{
					{Label: "前缀", Kind: protocol.SegFixed, Encoding: "ascii", Value: "VAL="},
					{Label: "读数", Kind: protocol.SegDecimalText, VarKey: "value", Width: 0, Decimals: 2, Align: protocol.AlignRight, Pad: protocol.PadSpace},
					{Label: "帧尾 (CR LF)", Kind: protocol.SegFixed, Encoding: "hex", Value: "0D 0A"},
				},
			},
		},
		Rules: []protocol.ResponseRule{
			{
				ID:           "read-cmd",
				Name:         "READ 查询",
				Enabled:      true,
				OnlyPollMode: false,
				MatchKind:    protocol.MatchExact,
				Encoding:     "ascii",
				Pattern:      "READ",
				IgnoreCRLF:   true,
				ReplyKind:    protocol.ReplyModeID,
				ReplyModeID:  "poll",
				Note:         "收到 READ 或 READ\\r\\n 时回复当前读数",
			},
		},
	}
}
