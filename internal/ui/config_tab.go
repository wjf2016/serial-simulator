package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	u "github.com/egoist/mygo/ui"

	"serial-simulator/internal/preset"
	"serial-simulator/internal/protocol"
)

func (a *App) loadDraft(id string) {
	for _, p := range a.presets {
		if p.ID == id {
			a.editPresetID = id
			a.draft = p.Clone()
			a.draftDirty = false
			a.editModeIdx = 0
			return
		}
	}
	if len(a.presets) > 0 {
		a.editPresetID = a.presets[0].ID
		a.draft = a.presets[0].Clone()
		a.draftDirty = false
		a.editModeIdx = 0
	}
}

func (a *App) viewConfigTab(c *u.Context) {
	u.Row(c).FillWidth().Grow(1).MinHeight(0).Gap(14).Children(func() {
		// 左侧预设列表栏
		u.Column(c).Width(235).FillHeight().Background(u.Hex("#F9FBFD")).Border(1, u.Hex(border)).Radius(8).Padding(10, 10).Gap(7).Children(func() {
			u.Text(c, "设备预设库").FontSize(13).Bold().TextColor(u.Hex(ink))
			u.Scroll(c.Key("cfg-preset-list")).FillWidth().Grow(1).MinHeight(80).Children(func() {
				u.Column(c).FillWidth().Gap(4).Children(func() {
					for _, pr := range a.presets {
						selected := pr.ID == a.editPresetID
						bg := paper
						if selected {
							bg = "#DAEAFB"
						}
						btn := u.ButtonBase(c.Key("cfg-item-"+pr.ID)).FillWidth().Padding(7, 9).Radius(6).
							Background(u.Hex(bg)).Border(1, u.Hex(border)).Label(pr.Name)
						if btn.Hovered() && !selected {
							btn = btn.Background(u.Hex("#EBF3FC"))
						}
						btn = btn.Children(func() {
							u.Column(c).FillWidth().Gap(2).Children(func() {
								title := pr.Name
								if pr.Builtin {
									title += " · 内置"
								}
								u.Text(c, title).FontSize(12).Bold().TextColor(u.Hex(ink)).SingleLine().Ellipsis("…")
								u.Text(c, fmt.Sprintf("%d/%d%s%d · %d 模式", pr.Serial.BaudRate, pr.Serial.DataBits, a.parityLabel(pr.Serial.Parity), pr.Serial.StopBits, len(pr.Modes))).
									FontSize(11).TextColor(u.Hex(muted))
							})
						})
						if btn.Clicked() {
							a.loadDraft(pr.ID)
						}
					}
				})
			})

			u.Row(c).FillWidth().Gap(5).Children(func() {
				if u.Button(c.Key("cfg-new"), "新建").Grow(1).Clicked() {
					a.createNewPreset()
				}
				if u.Button(c.Key("cfg-dup"), "复制").Grow(1).Clicked() {
					a.duplicatePreset()
				}
				if u.Button(c.Key("cfg-del"), "删除").Grow(1).Disabled(len(a.presets) <= 1).Clicked() {
					a.deleteDraftPreset()
				}
			})
			u.Row(c).FillWidth().Gap(5).Children(func() {
				if u.Button(c.Key("cfg-import"), "导入").Grow(1).Clicked() {
					a.importPreset()
				}
				if u.Button(c.Key("cfg-export"), "导出").Grow(1).Clicked() {
					a.exportPreset()
				}
			})
			u.Row(c).FillWidth().Gap(5).Children(func() {
				if u.Button(c.Key("cfg-open-dir"), "打开目录").Grow(1).Clicked() {
					if a.store != nil {
						if err := a.store.OpenDir(); err != nil {
							a.setNotice("打开目录失败："+err.Error(), true)
						}
					}
				}
				if u.Button(c.Key("cfg-restore"), "恢复默认").Grow(1).Clicked() {
					a.restoreBuiltins()
				}
			})
		})

		// 右侧编辑区
		u.Column(c).Grow(1).MinWidth(0).FillHeight().Gap(8).Children(func() {
			u.Row(c).FillWidth().AlignItems(u.Center).Gap(10).Children(func() {
				u.Segmented(c.Key("cfg-sections"), &a.editSection, "基础与变量", "模式与字段积木", "应答规则")
				u.Spacer(c)
				if a.draftDirty {
					u.Text(c, "有未保存修改").FontSize(11).Bold().TextColor(u.Hex(warnAmber)).Background(u.Hex(warnBg)).Radius(4).Padding(3, 8)
				}
				if u.PrimaryButton(c.Key("cfg-save"), "保存预设").Background(u.Hex(accent)).Clicked() {
					a.saveDraft()
				}
			})

			u.Scroll(c.Key(fmt.Sprintf("cfg-scroll-%s-%d", a.editPresetID, a.editSection))).FillWidth().Grow(1).MinHeight(0).Children(func() {
				u.Column(c).FillWidth().Gap(10).Padding(0, 4, 12, 0).Children(func() {
					switch a.editSection {
					case 0:
						a.cfgBasicAndVars(c)
					case 1:
						a.cfgModesAndSegments(c)
					case 2:
						a.cfgRules(c)
					}
				})
			})
		})
	})
}

func (a *App) cfgBasicAndVars(c *u.Context) {
	sectionCard(c, "基本信息与串口参数", func() {
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, "预设名称").Width(62).FontSize(12).TextColor(u.Hex(muted))
			if u.TextInput(c.Key("cfg-name"), &a.draft.Name).Grow(1).MinWidth(100).Changed() {
				a.draftDirty = true
			}
			u.Text(c, "ID").Width(24).FontSize(12).TextColor(u.Hex(muted))
			u.TextInput(c.Key("cfg-id"), &a.draft.ID).Width(150).ReadOnly(true)
		})
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, "说明").Width(62).FontSize(12).TextColor(u.Hex(muted))
			if u.TextInput(c.Key("cfg-desc"), &a.draft.Description).Grow(1).MinWidth(100).Changed() {
				a.draftDirty = true
			}
		})
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, "波特率").Width(62).FontSize(12).TextColor(u.Hex(muted))
			baudStr := fmt.Sprintf("%d", a.draft.Serial.BaudRate)
			if u.Select(c.Key("cfg-baud"), &baudStr, []string{"1200", "2400", "4800", "9600", "19200", "38400", "57600", "115200"}).Width(100).Changed() {
				fmt.Sscanf(baudStr, "%d", &a.draft.Serial.BaudRate)
				a.draftDirty = true
			}
			u.Text(c, "数据位").FontSize(12).TextColor(u.Hex(muted))
			dbStr := fmt.Sprintf("%d", a.draft.Serial.DataBits)
			if u.Select(c.Key("cfg-db"), &dbStr, []string{"7", "8"}).Width(64).Changed() {
				fmt.Sscanf(dbStr, "%d", &a.draft.Serial.DataBits)
				a.draftDirty = true
			}
			u.Text(c, "校验").FontSize(12).TextColor(u.Hex(muted))
			if u.Select(c.Key("cfg-parity"), &a.draft.Serial.Parity, []string{"none", "odd", "even", "mark", "space"}).Width(84).Changed() {
				a.draftDirty = true
			}
			u.Text(c, "停止位").FontSize(12).TextColor(u.Hex(muted))
			sbStr := fmt.Sprintf("%d", a.draft.Serial.StopBits)
			if u.Select(c.Key("cfg-sb"), &sbStr, []string{"1", "2"}).Width(64).Changed() {
				fmt.Sscanf(sbStr, "%d", &a.draft.Serial.StopBits)
				a.draftDirty = true
			}
		})
	})

	sectionCard(c, "设备变量定义", func() {
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.TextInput(c.Key("cfg-new-var-key"), &a.newVarKey).Placeholder("英文 Key（如 temp）").Width(150)
			u.TextInput(c.Key("cfg-new-var-label"), &a.newVarLabel).Placeholder("显示名称（如 温度）").Grow(1).MinWidth(100)
			if u.Button(c.Key("cfg-add-var"), "+ 添加数值变量").Clicked() {
				key := strings.TrimSpace(a.newVarKey)
				if key == "" {
					key = fmt.Sprintf("var%d", len(a.draft.Variables)+1)
				}
				label := strings.TrimSpace(a.newVarLabel)
				if label == "" {
					label = key
				}
				a.draft.Variables = append(a.draft.Variables, protocol.Variable{
					Key: key, Label: label, Type: protocol.VarNumber, Step: 1, Decimals: 2, Min: -1000, Max: 10000,
				})
				a.newVarKey, a.newVarLabel = "", ""
				a.draftDirty = true
			}
			if u.Button(c.Key("cfg-add-cvar"), "+ 添加计算变量").Clicked() {
				key := strings.TrimSpace(a.newVarKey)
				if key == "" {
					key = fmt.Sprintf("calc%d", len(a.draft.Variables)+1)
				}
				label := strings.TrimSpace(a.newVarLabel)
				if label == "" {
					label = key
				}
				a.draft.Variables = append(a.draft.Variables, protocol.Variable{
					Key: key, Label: label, Type: protocol.VarComputed, Decimals: 2, Formula: "0",
				})
				a.newVarKey, a.newVarLabel = "", ""
				a.draftDirty = true
			}
		})

		for i := range a.draft.Variables {
			v := &a.draft.Variables[i]
			pk := fmt.Sprintf("cfg-v-%d-", i)
			u.Column(c).FillWidth().Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(6).Padding(8, 10).Gap(5).Children(func() {
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, "Key").FontSize(11).TextColor(u.Hex(muted))
					if u.TextInput(c.Key(pk+"key"), &v.Key).Width(100).Changed() {
						a.draftDirty = true
					}
					u.Text(c, "名称").FontSize(11).TextColor(u.Hex(muted))
					if u.TextInput(c.Key(pk+"label"), &v.Label).Width(95).Changed() {
						a.draftDirty = true
					}
					u.Text(c, "单位").FontSize(11).TextColor(u.Hex(muted))
					if u.TextInput(c.Key(pk+"unit"), &v.Unit).Width(60).Changed() {
						a.draftDirty = true
					}
					if u.Select(c.Key(pk+"type"), &v.Type, []string{protocol.VarNumber, protocol.VarComputed}).Width(98).Changed() {
						a.draftDirty = true
					}
					u.Spacer(c)
					if u.Button(c.Key(pk+"del"), "删除").Clicked() {
						a.draft.Variables = append(a.draft.Variables[:i], a.draft.Variables[i+1:]...)
						a.draftDirty = true
						return
					}
				})
				if v.Type == protocol.VarComputed {
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, "公式").FontSize(11).TextColor(u.Hex(muted)).Width(30)
						if u.TextInput(c.Key(pk+"formula"), &v.Formula).Placeholder("如 max(0, round(weight * unitPrice, 2))").Grow(1).MinWidth(120).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "小数位").FontSize(11).TextColor(u.Hex(muted))
						dec := float64(v.Decimals)
						if u.NumberInput(c.Key(pk+"cdec"), &dec, 0, 6, 1).Width(58).Changed() {
							v.Decimals = int(dec)
							a.draftDirty = true
						}
					})
				} else {
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, "默认").FontSize(11).TextColor(u.Hex(muted))
						if u.NumberInput(c.Key(pk+"def"), &v.Default, -100000, 100000, 0.1).Width(78).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "范围").FontSize(11).TextColor(u.Hex(muted))
						if u.NumberInput(c.Key(pk+"min"), &v.Min, -100000, 100000, 1).Width(70).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "~").FontSize(11).TextColor(u.Hex(muted))
						if u.NumberInput(c.Key(pk+"max"), &v.Max, -100000, 100000, 1).Width(70).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "步长").FontSize(11).TextColor(u.Hex(muted))
						if u.NumberInput(c.Key(pk+"step"), &v.Step, 0.001, 1000, 0.01).Width(68).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "小数").FontSize(11).TextColor(u.Hex(muted))
						dec := float64(v.Decimals)
						if u.NumberInput(c.Key(pk+"dec"), &dec, 0, 6, 1).Width(54).Changed() {
							v.Decimals = int(dec)
							a.draftDirty = true
						}
					})
					u.Row(c).FillWidth().Gap(10).AlignItems(u.Center).Children(func() {
						if u.Checkbox(c.Key(pk+"zero"), &v.Zeroable, "可置零").Changed() {
							a.draftDirty = true
						}
						if u.Checkbox(c.Key(pk+"drift"), &v.DriftTarget, "叠加零漂").Changed() {
							a.draftDirty = true
						}
						if u.Checkbox(c.Key(pk+"stab"), &v.AffectsStab, "改动触发波动").Changed() {
							a.draftDirty = true
						}
						qStr := formatQuickValues(v.QuickValues)
						u.Text(c, "快捷值").FontSize(11).TextColor(u.Hex(muted))
						if u.TextInput(c.Key(pk+"qv"), &qStr).Placeholder("逗号分隔，如 0,0.2,1.02").Grow(1).MinWidth(100).Changed() {
							v.QuickValues = parseQuickValues(qStr)
							a.draftDirty = true
						}
					})
				}
			})
		}
	})
}

func (a *App) cfgModesAndSegments(c *u.Context) {
	sectionCard(c, "工作模式列表", func() {
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.TextInput(c.Key("cfg-new-mode"), &a.newModeName).Placeholder("新模式名称（如 定时上报）").Grow(1).MinWidth(120)
			if u.Button(c.Key("cfg-add-mode"), "+ 新增模式").Clicked() {
				name := strings.TrimSpace(a.newModeName)
				if name == "" {
					name = fmt.Sprintf("模式 %d", len(a.draft.Modes)+1)
				}
				id := fmt.Sprintf("mode-%d", len(a.draft.Modes)+1)
				a.draft.Modes = append(a.draft.Modes, protocol.WorkMode{
					ID: id, Name: name, Kind: protocol.ModeInterval, IntervalMs: 500, Segments: []protocol.Segment{},
				})
				a.editModeIdx = len(a.draft.Modes) - 1
				a.newModeName = ""
				a.draftDirty = true
			}
			if u.Button(c.Key("cfg-del-mode"), "删除当前模式").Disabled(len(a.draft.Modes) <= 1).Clicked() {
				idx := a.editModeIdx
				if idx >= 0 && idx < len(a.draft.Modes) {
					a.draft.Modes = append(a.draft.Modes[:idx], a.draft.Modes[idx+1:]...)
					if a.editModeIdx >= len(a.draft.Modes) {
						a.editModeIdx = len(a.draft.Modes) - 1
					}
					a.draftDirty = true
				}
			}
		})

		if len(a.draft.Modes) == 0 {
			return
		}
		if a.editModeIdx < 0 || a.editModeIdx >= len(a.draft.Modes) {
			a.editModeIdx = 0
		}
		labels := make([]string, len(a.draft.Modes))
		for i, m := range a.draft.Modes {
			labels[i] = m.Name
		}
		u.Segmented(c.Key("cfg-mode-pick"), &a.editModeIdx, labels...)

		m := &a.draft.Modes[a.editModeIdx]
		mk := fmt.Sprintf("cfg-m-%d-", a.editModeIdx)
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, "ID").FontSize(12).TextColor(u.Hex(muted))
			if u.TextInput(c.Key(mk+"id"), &m.ID).Width(90).Changed() {
				a.draftDirty = true
			}
			u.Text(c, "名称").FontSize(12).TextColor(u.Hex(muted))
			if u.TextInput(c.Key(mk+"name"), &m.Name).Width(150).Changed() {
				a.draftDirty = true
			}
			u.Text(c, "类型").FontSize(12).TextColor(u.Hex(muted))
			if u.Select(c.Key(mk+"kind"), &m.Kind, []string{protocol.ModeOff, protocol.ModeInterval, protocol.ModeStable, protocol.ModePoll}).Width(100).Changed() {
				a.draftDirty = true
			}
			if m.Kind == protocol.ModeInterval || m.Kind == protocol.ModeStable {
				u.Text(c, "间隔(ms)").FontSize(12).TextColor(u.Hex(muted))
				iv := float64(m.IntervalMs)
				if u.NumberInput(c.Key(mk+"iv"), &iv, 20, 60000, 50).Width(80).Changed() {
					m.IntervalMs = int(iv)
					a.draftDirty = true
				}
			}
		})
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, "说明").FontSize(12).TextColor(u.Hex(muted))
			if u.TextInput(c.Key(mk+"desc"), &m.Description).Grow(1).MinWidth(100).Changed() {
				a.draftDirty = true
			}
		})
	})

	if len(a.draft.Modes) == 0 {
		return
	}
	m := &a.draft.Modes[a.editModeIdx]
	varKeys := make([]string, 0, len(a.draft.Variables))
	for _, v := range a.draft.Variables {
		varKeys = append(varKeys, v.Key)
	}
	if len(varKeys) == 0 {
		varKeys = []string{""}
	}

	sectionCard(c, "字段积木（按顺序拼接为输出帧）", func() {
		if len(m.Segments) == 0 {
			u.Text(c, "当前模式无输出积木（不主动发送任何字节）。点击下方按钮添加积木块。").FontSize(12).TextColor(u.Hex(muted))
		}
		for i := range m.Segments {
			seg := &m.Segments[i]
			sk := fmt.Sprintf("cfg-seg-%d-%d-", a.editModeIdx, i)
			u.Column(c).FillWidth().Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(6).Padding(8, 10).Gap(5).Children(func() {
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, fmt.Sprintf("#%d", i+1)).Width(26).FontSize(11).Bold().TextColor(u.Hex(accent))
					if u.TextInput(c.Key(sk+"label"), &seg.Label).Placeholder("备注（如 净重5B）").Width(130).Changed() {
						a.draftDirty = true
					}
					if u.Select(c.Key(sk+"kind"), &seg.Kind, []string{protocol.SegFixed, protocol.SegScaledInt, protocol.SegDecimalText, protocol.SegStateText}).Width(120).Changed() {
						if seg.Kind == protocol.SegFixed && seg.Encoding == "" {
							seg.Encoding = "hex"
						}
						if (seg.Kind == protocol.SegScaledInt || seg.Kind == protocol.SegDecimalText) && seg.VarKey == "" && len(varKeys) > 0 {
							seg.VarKey = varKeys[0]
						}
						if seg.Kind == protocol.SegScaledInt && seg.Scale == 0 {
							seg.Scale = 1000
						}
						if seg.Kind == protocol.SegStateText && seg.TrueValue == "" && seg.FalseValue == "" {
							seg.TrueValue = "S"
							seg.FalseValue = "U"
						}
						a.draftDirty = true
					}
					u.Spacer(c)
					if u.Button(c.Key(sk+"up"), "↑").Disabled(i == 0).Padding(2, 8).Clicked() {
						m.Segments[i-1], m.Segments[i] = m.Segments[i], m.Segments[i-1]
						a.draftDirty = true
						return
					}
					if u.Button(c.Key(sk+"dn"), "↓").Disabled(i == len(m.Segments)-1).Padding(2, 8).Clicked() {
						m.Segments[i+1], m.Segments[i] = m.Segments[i], m.Segments[i+1]
						a.draftDirty = true
						return
					}
					if u.Button(c.Key(sk+"del"), "删除").Padding(2, 8).Clicked() {
						m.Segments = append(m.Segments[:i], m.Segments[i+1:]...)
						a.draftDirty = true
						return
					}
				})

				switch seg.Kind {
				case protocol.SegFixed:
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, "编码").FontSize(11).TextColor(u.Hex(muted))
						if u.Select(c.Key(sk+"enc"), &seg.Encoding, []string{"ascii", "hex"}).Width(76).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "内容").FontSize(11).TextColor(u.Hex(muted))
						if u.TextInput(c.Key(sk+"val"), &seg.Value).Placeholder("hex 如 0A 0D；ascii 如 ' KG' 或 \\x02").Grow(1).MinWidth(120).Changed() {
							a.draftDirty = true
						}
					})
				case protocol.SegScaledInt:
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, "变量").FontSize(11).TextColor(u.Hex(muted))
						if u.Select(c.Key(sk+"var"), &seg.VarKey, varKeys).Width(100).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "乘数").FontSize(11).TextColor(u.Hex(muted))
						if u.NumberInput(c.Key(sk+"scale"), &seg.Scale, 0.001, 1000000, 10).Width(76).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "总宽").FontSize(11).TextColor(u.Hex(muted))
						w := float64(seg.Width)
						if u.NumberInput(c.Key(sk+"width"), &w, 0, 32, 1).Width(56).Changed() {
							seg.Width = int(w)
							a.draftDirty = true
						}
						u.Text(c, "符号").FontSize(11).TextColor(u.Hex(muted))
						if seg.Sign == "" {
							seg.Sign = protocol.SignNone
						}
						if u.Select(c.Key(sk+"sign"), &seg.Sign, []string{protocol.SignNone, protocol.SignSpaceMinus, protocol.SignPlusMinus}).Width(108).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "补位").FontSize(11).TextColor(u.Hex(muted))
						if seg.Pad == "" {
							seg.Pad = protocol.PadSpace
						}
						if u.Select(c.Key(sk+"pad"), &seg.Pad, []string{protocol.PadSpace, protocol.PadZero}).Width(74).Changed() {
							a.draftDirty = true
						}
					})
				case protocol.SegDecimalText:
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, "变量").FontSize(11).TextColor(u.Hex(muted))
						if u.Select(c.Key(sk+"dvar"), &seg.VarKey, varKeys).Width(100).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "小数").FontSize(11).TextColor(u.Hex(muted))
						dc := float64(seg.Decimals)
						if u.NumberInput(c.Key(sk+"ddec"), &dc, 0, 8, 1).Width(54).Changed() {
							seg.Decimals = int(dc)
							a.draftDirty = true
						}
						u.Text(c, "总宽").FontSize(11).TextColor(u.Hex(muted))
						w := float64(seg.Width)
						if u.NumberInput(c.Key(sk+"dwidth"), &w, 0, 32, 1).Width(56).Changed() {
							seg.Width = int(w)
							a.draftDirty = true
						}
						u.Text(c, "对齐").FontSize(11).TextColor(u.Hex(muted))
						if seg.Align == "" {
							seg.Align = protocol.AlignRight
						}
						if u.Select(c.Key(sk+"dalign"), &seg.Align, []string{protocol.AlignRight, protocol.AlignLeft}).Width(74).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "补位").FontSize(11).TextColor(u.Hex(muted))
						if seg.Pad == "" {
							seg.Pad = protocol.PadSpace
						}
						if u.Select(c.Key(sk+"dpad"), &seg.Pad, []string{protocol.PadSpace, protocol.PadZero}).Width(74).Changed() {
							a.draftDirty = true
						}
					})
				case protocol.SegStateText:
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, "稳定输出").FontSize(11).TextColor(u.Hex(muted))
						if u.TextInput(c.Key(sk+"true"), &seg.TrueValue).Placeholder("如 S").Width(90).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "波动输出").FontSize(11).TextColor(u.Hex(muted))
						if u.TextInput(c.Key(sk+"false"), &seg.FalseValue).Placeholder("如 U").Width(90).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "随「稳定状态」开关自动切换").FontSize(11).TextColor(u.Hex(muted))
					})
				}
			})
		}

		u.Row(c).FillWidth().Gap(6).Children(func() {
			if u.Button(c.Key("add-seg-fixed"), "+ 固定字节").Clicked() {
				m.Segments = append(m.Segments, protocol.Segment{Label: "固定字节", Kind: protocol.SegFixed, Encoding: "hex", Value: "0A 0D"})
				a.draftDirty = true
			}
			if u.Button(c.Key("add-seg-scaled"), "+ 缩放整数").Clicked() {
				m.Segments = append(m.Segments, protocol.Segment{Label: "缩放整数", Kind: protocol.SegScaledInt, VarKey: varKeys[0], Scale: 1000, Width: 5, Sign: protocol.SignSpaceMinus, Pad: protocol.PadZero})
				a.draftDirty = true
			}
			if u.Button(c.Key("add-seg-dec"), "+ 小数文本").Clicked() {
				m.Segments = append(m.Segments, protocol.Segment{Label: "小数文本", Kind: protocol.SegDecimalText, VarKey: varKeys[0], Decimals: 3, Width: 7, Align: protocol.AlignRight, Pad: protocol.PadSpace})
				a.draftDirty = true
			}
			if u.Button(c.Key("add-seg-state"), "+ 状态文本").Clicked() {
				m.Segments = append(m.Segments, protocol.Segment{Label: "状态位 (S/U)", Kind: protocol.SegStateText, TrueValue: "S", FalseValue: "U"})
				a.draftDirty = true
			}
		})
	})

	// 实时帧预览
	vals, ew := protocol.EvalVariables(a.draft.Variables, nil, 0)
	frame, fw := protocol.BuildFrame(m.Segments, vals)
	sectionCard(c, fmt.Sprintf("实时帧预览（按变量默认值计算 · 共 %d 字节）", len(frame)), func() {
		txt := protocol.FormatReadable(frame)
		hx := protocol.FormatHex(frame)
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.Text(c, "TXT").Width(34).FontSize(11).Bold().TextColor(u.Hex(muted))
			u.TextInput(c.Key("cfg-prev-txt"), &txt).ReadOnly(true).Grow(1).MinWidth(0)
		})
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.Text(c, "HEX").Width(34).FontSize(11).Bold().TextColor(u.Hex(muted))
			u.TextInput(c.Key("cfg-prev-hex"), &hx).ReadOnly(true).Grow(1).MinWidth(0)
		})
		for _, w := range append(ew, fw...) {
			u.Text(c, "⚠ "+w).FontSize(11).TextColor(u.Hex(warnAmber))
		}
	})
}

func (a *App) cfgRules(c *u.Context) {
	modeIDs := make([]string, 0, len(a.draft.Modes))
	for _, m := range a.draft.Modes {
		modeIDs = append(modeIDs, m.ID)
	}
	if len(modeIDs) == 0 {
		modeIDs = []string{""}
	}

	sectionCard(c, "指令应答规则", func() {
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.TextInput(c.Key("cfg-new-rule"), &a.newRuleName).Placeholder("规则名称（如 查询重量）").Grow(1).MinWidth(120)
			if u.Button(c.Key("cfg-add-rule"), "+ 添加应答规则").Clicked() {
				name := strings.TrimSpace(a.newRuleName)
				if name == "" {
					name = fmt.Sprintf("规则 %d", len(a.draft.Rules)+1)
				}
				a.draft.Rules = append(a.draft.Rules, protocol.ResponseRule{
					ID: fmt.Sprintf("rule-%d", len(a.draft.Rules)+1), Name: name, Enabled: true,
					MatchKind: protocol.MatchExact, Encoding: "ascii", Pattern: "P",
					IgnoreCRLF: true, ReplyKind: protocol.ReplyActiveMode, ReplyEnc: "ascii",
				})
				a.newRuleName = ""
				a.draftDirty = true
			}
		})

		if len(a.draft.Rules) == 0 {
			u.Text(c, "暂无应答规则。添加后可在收到指定指令时自动回复数据帧。").FontSize(12).TextColor(u.Hex(muted))
		}

		for i := range a.draft.Rules {
			r := &a.draft.Rules[i]
			rk := fmt.Sprintf("cfg-r-%d-", i)
			u.Column(c).FillWidth().Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(6).Padding(8, 10).Gap(6).Children(func() {
				u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
					if u.Checkbox(c.Key(rk+"en"), &r.Enabled, "启用").Changed() {
						a.draftDirty = true
					}
					if u.TextInput(c.Key(rk+"name"), &r.Name).Width(150).Changed() {
						a.draftDirty = true
					}
					if u.Checkbox(c.Key(rk+"poll"), &r.OnlyPollMode, "仅应答模式生效").Changed() {
						a.draftDirty = true
					}
					u.Spacer(c)
					if u.Button(c.Key(rk+"del"), "删除").Clicked() {
						a.draft.Rules = append(a.draft.Rules[:i], a.draft.Rules[i+1:]...)
						a.draftDirty = true
						return
					}
				})
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, "匹配").FontSize(11).TextColor(u.Hex(muted))
					if u.Select(c.Key(rk+"mk"), &r.MatchKind, []string{protocol.MatchExact, protocol.MatchPrefix}).Width(80).Changed() {
						a.draftDirty = true
					}
					if u.Select(c.Key(rk+"enc"), &r.Encoding, []string{"ascii", "hex"}).Width(72).Changed() {
						a.draftDirty = true
					}
					if u.TextInput(c.Key(rk+"pat"), &r.Pattern).Placeholder("匹配内容，如 P 或 50").Grow(1).MinWidth(80).Changed() {
						a.draftDirty = true
					}
					if u.Checkbox(c.Key(rk+"crlf"), &r.IgnoreCRLF, "忽略尾部 CR/LF").Changed() {
						a.draftDirty = true
					}
				})
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, "回复").FontSize(11).TextColor(u.Hex(muted))
					if u.Select(c.Key(rk+"rk"), &r.ReplyKind, []string{protocol.ReplyActiveMode, protocol.ReplyModeID, protocol.ReplyFixed, protocol.ReplyNone}).Width(112).Changed() {
						a.draftDirty = true
					}
					switch r.ReplyKind {
					case protocol.ReplyModeID:
						if u.Select(c.Key(rk+"rmid"), &r.ReplyModeID, modeIDs).Width(120).Changed() {
							a.draftDirty = true
						}
					case protocol.ReplyFixed:
						if r.ReplyEnc == "" {
							r.ReplyEnc = "ascii"
						}
						if u.Select(c.Key(rk+"renc"), &r.ReplyEnc, []string{"ascii", "hex"}).Width(72).Changed() {
							a.draftDirty = true
						}
						if u.TextInput(c.Key(rk+"rval"), &r.ReplyValue).Placeholder("固定回复内容").Grow(1).MinWidth(100).Changed() {
							a.draftDirty = true
						}
					}
					u.Text(c, "切换模式").FontSize(11).TextColor(u.Hex(muted))
					swOpts := append([]string{"（不切换）"}, modeIDs...)
					curSw := r.SwitchModeID
					if curSw == "" {
						curSw = "（不切换）"
					}
					if u.Select(c.Key(rk+"sw"), &curSw, swOpts).Width(116).Changed() {
						if curSw == "（不切换）" {
							r.SwitchModeID = ""
						} else {
							r.SwitchModeID = curSw
						}
						a.draftDirty = true
					}
				})
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, "备注").FontSize(11).TextColor(u.Hex(muted))
					if u.TextInput(c.Key(rk+"note"), &r.Note).Placeholder("备注说明").Grow(1).MinWidth(80).Changed() {
						a.draftDirty = true
					}
				})
			})
		}
	})
}

func (a *App) createNewPreset() {
	id := preset.GenerateID("custom-device")
	p := protocol.Preset{
		ID:          id,
		Name:        "新建串口设备",
		Description: "自定义串口外设预设",
		Serial:      protocol.SerialConfig{BaudRate: 9600, DataBits: 8, Parity: "none", StopBits: 1},
		Variables: []protocol.Variable{
			{Key: "value", Label: "数值", Type: protocol.VarNumber, Default: 1, Min: 0, Max: 1000, Step: 1, Decimals: 2, Zeroable: true},
		},
		Modes: []protocol.WorkMode{
			{
				ID: "send", Name: "定时发送", Kind: protocol.ModeInterval, IntervalMs: 1000,
				Segments: []protocol.Segment{
					{Label: "数值", Kind: protocol.SegDecimalText, VarKey: "value", Decimals: 2, Align: protocol.AlignRight, Pad: protocol.PadSpace},
					{Label: "帧尾", Kind: protocol.SegFixed, Encoding: "hex", Value: "0D 0A"},
				},
			},
		},
		Rules: []protocol.ResponseRule{},
	}
	if a.store != nil {
		if err := a.store.Save(p); err != nil {
			a.setNotice("创建预设失败："+err.Error(), true)
			return
		}
	}
	a.presets = append(a.presets, p)
	a.loadDraft(p.ID)
	a.setNotice("已新建预设："+p.Name, false)
}

func (a *App) duplicatePreset() {
	cp := a.draft.Clone()
	cp.ID = preset.GenerateID(cp.Name + "-copy")
	cp.Name = cp.Name + "（副本）"
	cp.Builtin = false
	if a.store != nil {
		if err := a.store.Save(cp); err != nil {
			a.setNotice("复制预设失败："+err.Error(), true)
			return
		}
	}
	a.presets = append(a.presets, cp)
	a.loadDraft(cp.ID)
	a.setNotice("已复制预设："+cp.Name, false)
}

func (a *App) deleteDraftPreset() {
	if len(a.presets) <= 1 {
		return
	}
	r, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.window, Title: "删除预设", Type: mygo.MessageWarning,
		Message:       "确定删除设备预设「" + a.draft.Name + "」？",
		Detail:        "内置预设删除后仍可通过「恢复默认」重新生成。",
		Buttons:       []string{"取消", "确认删除"},
		DefaultButton: 0, CancelButton: 0,
	})
	if err != nil || r.Button != 1 {
		return
	}
	id := a.draft.ID
	if a.store != nil {
		if err := a.store.Delete(id); err != nil {
			a.setNotice("删除失败："+err.Error(), true)
			return
		}
	}
	var kept []protocol.Preset
	for _, p := range a.presets {
		if p.ID != id {
			kept = append(kept, p)
		}
	}
	a.presets = kept
	if len(a.presets) > 0 {
		a.loadDraft(a.presets[0].ID)
		if a.selectedPreset == id {
			a.selectRunPreset(a.presets[0].ID)
		}
	}
	a.setNotice("已删除预设："+id, false)
}

func (a *App) saveDraft() {
	if strings.TrimSpace(a.draft.Name) == "" {
		a.setNotice("预设名称不能为空。", true)
		return
	}
	if a.store != nil {
		if err := a.store.Save(a.draft); err != nil {
			a.setNotice("保存预设失败："+err.Error(), true)
			return
		}
	}
	updated := false
	for i := range a.presets {
		if a.presets[i].ID == a.draft.ID {
			a.presets[i] = a.draft.Clone()
			updated = true
			break
		}
	}
	if !updated {
		a.presets = append(a.presets, a.draft.Clone())
	}
	a.draftDirty = false
	if a.selectedPreset == a.draft.ID {
		a.syncEngine()
	}
	a.setNotice("已保存预设「"+a.draft.Name+"」。", false)
}

func (a *App) importPreset() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  a.window,
		Title:   "导入设备预设 JSON",
		Filters: []mygo.FileFilter{{Name: "JSON 文件", Extensions: []string{"json"}}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	if a.store == nil {
		return
	}
	p, err := a.store.ImportFile(paths[0])
	if err != nil {
		a.setNotice("导入失败："+err.Error(), true)
		return
	}
	a.presets = append(a.presets, p)
	a.loadDraft(p.ID)
	a.setNotice("已导入预设："+p.Name, false)
}

func (a *App) exportPreset() {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.window,
		Title:       "导出设备预设 JSON",
		DefaultPath: a.draft.ID + ".json",
		Filters:     []mygo.FileFilter{{Name: "JSON 文件", Extensions: []string{"json"}}},
	})
	if err != nil || path == "" || a.store == nil {
		return
	}
	if err := a.store.ExportFile(path, a.draft); err != nil {
		a.setNotice("导出失败："+err.Error(), true)
		return
	}
	a.setNotice("已导出预设到："+path, false)
}

func (a *App) restoreBuiltins() {
	if a.store == nil {
		return
	}
	if err := a.store.RestoreBuiltins(); err != nil {
		a.setNotice("恢复默认预设失败："+err.Error(), true)
		return
	}
	list, err := a.store.LoadAll()
	if err != nil {
		a.setNotice("重载预设失败："+err.Error(), true)
		return
	}
	a.presets = list
	a.loadDraft(preset.DahuaPresetID)
	if a.selectedPreset == preset.DahuaPresetID {
		a.selectRunPreset(preset.DahuaPresetID)
	}
	a.setNotice("已恢复全部内置默认预设。", false)
}

func formatQuickValues(vals []float64) string {
	if len(vals) == 0 {
		return ""
	}
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = fmt.Sprintf("%g", v)
	}
	return strings.Join(parts, ", ")
}
