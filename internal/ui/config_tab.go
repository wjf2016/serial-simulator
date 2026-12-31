package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	u "github.com/egoist/mygo/ui"

	"serial-simulator/internal/i18n"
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
			u.Text(c, i18n.T("cfg.libraryTitle")).FontSize(13).Bold().TextColor(u.Hex(ink))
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
									title += i18n.T("cfg.builtinSuffix")
								}
								u.Text(c, title).FontSize(12).Bold().TextColor(u.Hex(ink)).SingleLine().Ellipsis("…")
								u.Text(c, i18n.Tf("cfg.presetMeta", pr.Serial.BaudRate, pr.Serial.DataBits, a.parityLabel(pr.Serial.Parity), pr.Serial.StopBits, len(pr.Modes))).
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
				if u.Button(c.Key("cfg-new"), i18n.T("cfg.new")).Grow(1).Clicked() {
					a.createNewPreset()
				}
				if u.Button(c.Key("cfg-dup"), i18n.T("cfg.dup")).Grow(1).Clicked() {
					a.duplicatePreset()
				}
			})
			u.Row(c).FillWidth().Gap(5).Children(func() {
				if u.Button(c.Key("cfg-del"), i18n.T("cfg.del")).Grow(1).Disabled(len(a.presets) <= 1).Clicked() {
					a.deleteDraftPreset()
				}
				if u.Button(c.Key("cfg-restore"), i18n.T("cfg.restore")).Grow(1).Clicked() {
					a.restoreBuiltins()
				}
			})
			u.Row(c).FillWidth().Gap(5).Children(func() {
				if u.Button(c.Key("cfg-import"), i18n.T("cfg.import")).Grow(1).Clicked() {
					a.importPreset()
				}
				if u.Button(c.Key("cfg-export"), i18n.T("cfg.export")).Grow(1).Clicked() {
					a.exportPreset()
				}
			})
			if u.Button(c.Key("cfg-open-dir"), i18n.T("cfg.openDir")).FillWidth().Clicked() {
				if a.store != nil {
					if err := a.store.OpenDir(); err != nil {
						a.setNotice(i18n.Tf("cfg.openDirFail", err.Error()), true)
					}
				}
			}
		})

		// 右侧编辑区
		u.Column(c).Grow(1).MinWidth(0).FillHeight().Gap(8).Children(func() {
			u.Row(c).FillWidth().AlignItems(u.Center).Gap(10).Children(func() {
				u.Segmented(c.Key("cfg-sections"), &a.editSection, i18n.T("cfg.secBasic"), i18n.T("cfg.secModes"), i18n.T("cfg.secRules"))
				u.Spacer(c)
				if a.draftDirty {
					u.Text(c, i18n.T("cfg.dirty")).FontSize(11).Bold().TextColor(u.Hex(warnAmber)).Background(u.Hex(warnBg)).Radius(4).Padding(3, 8)
				}
				if u.PrimaryButton(c.Key("cfg-save"), i18n.T("cfg.save")).Background(u.Hex(accent)).Clicked() {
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
	sectionCard(c, i18n.T("cfg.basicCardTitle"), func() {
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, i18n.T("cfg.presetName")).Width(62).FontSize(12).TextColor(u.Hex(muted))
			if u.TextInput(c.Key("cfg-name"), &a.draft.Name).Grow(1).MinWidth(100).Changed() {
				a.draftDirty = true
			}
			u.Text(c, "ID").Width(24).FontSize(12).TextColor(u.Hex(muted))
			u.TextInput(c.Key("cfg-id"), &a.draft.ID).Width(150).ReadOnly(true)
		})
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, i18n.T("cfg.desc")).Width(62).FontSize(12).TextColor(u.Hex(muted))
			if u.TextInput(c.Key("cfg-desc"), &a.draft.Description).Grow(1).MinWidth(100).Changed() {
				a.draftDirty = true
			}
		})
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, i18n.T("cfg.baud")).Width(62).FontSize(12).TextColor(u.Hex(muted)).SingleLine()
			baudStr := fmt.Sprintf("%d", a.draft.Serial.BaudRate)
			if u.Select(c.Key("cfg-baud"), &baudStr, []string{"1200", "2400", "4800", "9600", "19200", "38400", "57600", "115200"}).Width(120).Changed() {
				fmt.Sscanf(baudStr, "%d", &a.draft.Serial.BaudRate)
				a.draftDirty = true
			}
			u.Text(c, i18n.T("cfg.dataBits")).Width(68).FontSize(12).TextColor(u.Hex(muted)).SingleLine()
			dbStr := fmt.Sprintf("%d", a.draft.Serial.DataBits)
			if u.Select(c.Key("cfg-db"), &dbStr, []string{"7", "8"}).Width(84).Changed() {
				fmt.Sscanf(dbStr, "%d", &a.draft.Serial.DataBits)
				a.draftDirty = true
			}
			u.Spacer(c)
		})
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, i18n.T("cfg.parity")).Width(62).FontSize(12).TextColor(u.Hex(muted)).SingleLine()
			if u.Select(c.Key("cfg-parity"), &a.draft.Serial.Parity, []string{"none", "odd", "even", "mark", "space"}).Width(120).Changed() {
				a.draftDirty = true
			}
			u.Text(c, i18n.T("cfg.stopBits")).Width(68).FontSize(12).TextColor(u.Hex(muted)).SingleLine()
			sbStr := fmt.Sprintf("%d", a.draft.Serial.StopBits)
			if u.Select(c.Key("cfg-sb"), &sbStr, []string{"1", "2"}).Width(84).Changed() {
				fmt.Sscanf(sbStr, "%d", &a.draft.Serial.StopBits)
				a.draftDirty = true
			}
			u.Spacer(c)
		})
	})

	sectionCard(c, i18n.T("cfg.varsCardTitle"), func() {
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.TextInput(c.Key("cfg-new-var-key"), &a.newVarKey).Placeholder(i18n.T("cfg.newVarKeyPh")).Width(150)
			u.TextInput(c.Key("cfg-new-var-label"), &a.newVarLabel).Placeholder(i18n.T("cfg.newVarLabelPh")).Grow(1).MinWidth(100)
			if u.Button(c.Key("cfg-add-var"), i18n.T("cfg.addVar")).Clicked() {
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
			if u.Button(c.Key("cfg-add-cvar"), i18n.T("cfg.addComputedVar")).Clicked() {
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
					u.Text(c, i18n.T("cfg.varName")).FontSize(11).TextColor(u.Hex(muted))
					if u.TextInput(c.Key(pk+"label"), &v.Label).Width(95).Changed() {
						a.draftDirty = true
					}
					u.Text(c, i18n.T("cfg.varUnit")).FontSize(11).TextColor(u.Hex(muted))
					if u.TextInput(c.Key(pk+"unit"), &v.Unit).Width(60).Changed() {
						a.draftDirty = true
					}
					if u.Select(c.Key(pk+"type"), &v.Type, []string{protocol.VarNumber, protocol.VarComputed}).Width(98).Changed() {
						a.draftDirty = true
					}
					u.Spacer(c)
					if u.Button(c.Key(pk+"del"), i18n.T("cfg.del")).Clicked() {
						a.draft.Variables = append(a.draft.Variables[:i], a.draft.Variables[i+1:]...)
						a.draftDirty = true
						return
					}
				})
				if v.Type == protocol.VarComputed {
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.formula")).FontSize(11).TextColor(u.Hex(muted)).Width(44)
						if u.TextInput(c.Key(pk+"formula"), &v.Formula).Placeholder(i18n.T("cfg.formulaPh")).Grow(1).MinWidth(120).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.decimals")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						dec := float64(v.Decimals)
						if u.NumberInput(c.Key(pk+"cdec"), &dec, 0, 6, 1).Changed() {
							v.Decimals = int(dec)
							a.draftDirty = true
						}
					})
				} else {
					u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.default")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if u.NumberInput(c.Key(pk+"def"), &v.Default, -100000, 100000, 0.1).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.range")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if u.NumberInput(c.Key(pk+"min"), &v.Min, -100000, 100000, 1).Changed() {
							a.draftDirty = true
						}
						u.Text(c, "~").FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if u.NumberInput(c.Key(pk+"max"), &v.Max, -100000, 100000, 1).Changed() {
							a.draftDirty = true
						}
					})
					u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.step")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if u.NumberInput(c.Key(pk+"step"), &v.Step, 0.001, 1000, 0.01).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.decShort")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						dec := float64(v.Decimals)
						if u.NumberInput(c.Key(pk+"dec"), &dec, 0, 6, 1).Changed() {
							v.Decimals = int(dec)
							a.draftDirty = true
						}
					})
					u.Row(c).FillWidth().Gap(10).AlignItems(u.Center).Children(func() {
						if u.Checkbox(c.Key(pk+"zero"), &v.Zeroable, i18n.T("cfg.zeroable")).Changed() {
							a.draftDirty = true
						}
						if u.Checkbox(c.Key(pk+"drift"), &v.DriftTarget, i18n.T("cfg.driftTarget")).Changed() {
							a.draftDirty = true
						}
						if u.Checkbox(c.Key(pk+"stab"), &v.AffectsStab, i18n.T("cfg.affectsStab")).Changed() {
							a.draftDirty = true
						}
						qStr := formatQuickValues(v.QuickValues)
						u.Text(c, i18n.T("cfg.quickValues")).FontSize(11).TextColor(u.Hex(muted))
						if u.TextInput(c.Key(pk+"qv"), &qStr).Placeholder(i18n.T("cfg.quickValuesPh")).Grow(1).MinWidth(100).Changed() {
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
	sectionCard(c, i18n.T("cfg.modesCardTitle"), func() {
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.TextInput(c.Key("cfg-new-mode"), &a.newModeName).Placeholder(i18n.T("cfg.newModePh")).Grow(1).MinWidth(120)
			if u.Button(c.Key("cfg-add-mode"), i18n.T("cfg.addMode")).Clicked() {
				name := strings.TrimSpace(a.newModeName)
				if name == "" {
					name = i18n.Tf("cfg.defaultModeName", len(a.draft.Modes)+1)
				}
				id := fmt.Sprintf("mode-%d", len(a.draft.Modes)+1)
				a.draft.Modes = append(a.draft.Modes, protocol.WorkMode{
					ID: id, Name: name, Kind: protocol.ModeInterval, IntervalMs: 500, Segments: []protocol.Segment{},
				})
				a.editModeIdx = len(a.draft.Modes) - 1
				a.newModeName = ""
				a.draftDirty = true
			}
			if u.Button(c.Key("cfg-del-mode"), i18n.T("cfg.delMode")).Disabled(len(a.draft.Modes) <= 1).Clicked() {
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
			u.Text(c, i18n.T("cfg.varName")).FontSize(12).TextColor(u.Hex(muted))
			if u.TextInput(c.Key(mk+"name"), &m.Name).Width(150).Changed() {
				a.draftDirty = true
			}
			u.Text(c, i18n.T("cfg.modeKind")).FontSize(12).TextColor(u.Hex(muted))
			if u.Select(c.Key(mk+"kind"), &m.Kind, []string{protocol.ModeOff, protocol.ModeInterval, protocol.ModeStable, protocol.ModePoll}).Width(100).Changed() {
				a.draftDirty = true
			}
			if m.Kind == protocol.ModeInterval || m.Kind == protocol.ModeStable {
				u.Text(c, i18n.T("cfg.intervalMs")).FontSize(12).TextColor(u.Hex(muted)).SingleLine()
				iv := float64(m.IntervalMs)
				if u.NumberInput(c.Key(mk+"iv"), &iv, 20, 60000, 50).Changed() {
					m.IntervalMs = int(iv)
					a.draftDirty = true
				}
			}
		})
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, i18n.T("cfg.desc")).FontSize(12).TextColor(u.Hex(muted))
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

	sectionCard(c, i18n.T("cfg.segmentsTitle"), func() {
		if len(m.Segments) == 0 {
			u.Text(c, i18n.T("cfg.segmentsEmpty")).FontSize(12).TextColor(u.Hex(muted))
		}
		for i := range m.Segments {
			seg := &m.Segments[i]
			sk := fmt.Sprintf("cfg-seg-%d-%d-", a.editModeIdx, i)
			u.Column(c).FillWidth().Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(6).Padding(8, 10).Gap(5).Children(func() {
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, fmt.Sprintf("#%d", i+1)).Width(26).FontSize(11).Bold().TextColor(u.Hex(accent))
					if u.TextInput(c.Key(sk+"label"), &seg.Label).Placeholder(i18n.T("cfg.segLabelPh")).Width(130).Changed() {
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
					if u.Button(c.Key(sk+"del"), i18n.T("cfg.del")).Padding(2, 8).Clicked() {
						m.Segments = append(m.Segments[:i], m.Segments[i+1:]...)
						a.draftDirty = true
						return
					}
				})

				switch seg.Kind {
				case protocol.SegFixed:
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.segEnc")).FontSize(11).TextColor(u.Hex(muted))
						if u.Select(c.Key(sk+"enc"), &seg.Encoding, []string{"ascii", "hex"}).Width(76).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.segContent")).FontSize(11).TextColor(u.Hex(muted))
						if u.TextInput(c.Key(sk+"val"), &seg.Value).Placeholder(i18n.T("cfg.segContentPh")).Grow(1).MinWidth(120).Changed() {
							a.draftDirty = true
						}
					})
				case protocol.SegScaledInt:
					u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.segVar")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if u.Select(c.Key(sk+"var"), &seg.VarKey, varKeys).Width(120).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.segScale")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if u.NumberInput(c.Key(sk+"scale"), &seg.Scale, 0.001, 1000000, 10).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.segWidth")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						w := float64(seg.Width)
						if u.NumberInput(c.Key(sk+"width"), &w, 0, 32, 1).Changed() {
							seg.Width = int(w)
							a.draftDirty = true
						}
					})
					u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.segSign")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if seg.Sign == "" {
							seg.Sign = protocol.SignNone
						}
						if u.Select(c.Key(sk+"sign"), &seg.Sign, []string{protocol.SignNone, protocol.SignSpaceMinus, protocol.SignPlusMinus}).Width(128).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.segPad")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if seg.Pad == "" {
							seg.Pad = protocol.PadSpace
						}
						if u.Select(c.Key(sk+"pad"), &seg.Pad, []string{protocol.PadSpace, protocol.PadZero}).Width(96).Changed() {
							a.draftDirty = true
						}
					})
				case protocol.SegDecimalText:
					u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.segVar")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if u.Select(c.Key(sk+"dvar"), &seg.VarKey, varKeys).Width(120).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.decShort")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						dc := float64(seg.Decimals)
						if u.NumberInput(c.Key(sk+"ddec"), &dc, 0, 8, 1).Changed() {
							seg.Decimals = int(dc)
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.segWidth")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						w := float64(seg.Width)
						if u.NumberInput(c.Key(sk+"dwidth"), &w, 0, 32, 1).Changed() {
							seg.Width = int(w)
							a.draftDirty = true
						}
					})
					u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.segAlign")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if seg.Align == "" {
							seg.Align = protocol.AlignRight
						}
						if u.Select(c.Key(sk+"dalign"), &seg.Align, []string{protocol.AlignRight, protocol.AlignLeft}).Width(96).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.segPad")).FontSize(11).TextColor(u.Hex(muted)).SingleLine()
						if seg.Pad == "" {
							seg.Pad = protocol.PadSpace
						}
						if u.Select(c.Key(sk+"dpad"), &seg.Pad, []string{protocol.PadSpace, protocol.PadZero}).Width(96).Changed() {
							a.draftDirty = true
						}
					})
				case protocol.SegStateText:
					u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("cfg.segTrue")).FontSize(11).TextColor(u.Hex(muted))
						if u.TextInput(c.Key(sk+"true"), &seg.TrueValue).Placeholder(i18n.T("cfg.segTruePh")).Width(90).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.segFalse")).FontSize(11).TextColor(u.Hex(muted))
						if u.TextInput(c.Key(sk+"false"), &seg.FalseValue).Placeholder(i18n.T("cfg.segFalsePh")).Width(90).Changed() {
							a.draftDirty = true
						}
						u.Text(c, i18n.T("cfg.segStateHint")).FontSize(11).TextColor(u.Hex(muted))
					})
				}
			})
		}

		u.Row(c).FillWidth().Gap(6).Children(func() {
			if u.Button(c.Key("add-seg-fixed"), i18n.T("cfg.addSegFixed")).Clicked() {
				m.Segments = append(m.Segments, protocol.Segment{Label: i18n.T("cfg.segDefaultFixed"), Kind: protocol.SegFixed, Encoding: "hex", Value: "0A 0D"})
				a.draftDirty = true
			}
			if u.Button(c.Key("add-seg-scaled"), i18n.T("cfg.addSegScaled")).Clicked() {
				m.Segments = append(m.Segments, protocol.Segment{Label: i18n.T("cfg.segDefaultScaled"), Kind: protocol.SegScaledInt, VarKey: varKeys[0], Scale: 1000, Width: 5, Sign: protocol.SignSpaceMinus, Pad: protocol.PadZero})
				a.draftDirty = true
			}
			if u.Button(c.Key("add-seg-dec"), i18n.T("cfg.addSegDec")).Clicked() {
				m.Segments = append(m.Segments, protocol.Segment{Label: i18n.T("cfg.segDefaultDec"), Kind: protocol.SegDecimalText, VarKey: varKeys[0], Decimals: 3, Width: 7, Align: protocol.AlignRight, Pad: protocol.PadSpace})
				a.draftDirty = true
			}
			if u.Button(c.Key("add-seg-state"), i18n.T("cfg.addSegState")).Clicked() {
				m.Segments = append(m.Segments, protocol.Segment{Label: i18n.T("cfg.segDefaultState"), Kind: protocol.SegStateText, TrueValue: "S", FalseValue: "U"})
				a.draftDirty = true
			}
		})
	})

	// 实时帧预览
	vals, ew := protocol.EvalVariables(a.draft.Variables, nil, 0)
	frame, fw := protocol.BuildFrame(m.Segments, vals)
	sectionCard(c, i18n.Tf("cfg.previewTitle", len(frame)), func() {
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

	sectionCard(c, i18n.T("cfg.rulesTitle"), func() {
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.TextInput(c.Key("cfg-new-rule"), &a.newRuleName).Placeholder(i18n.T("cfg.newRulePh")).Grow(1).MinWidth(120)
			if u.Button(c.Key("cfg-add-rule"), i18n.T("cfg.addRule")).Clicked() {
				name := strings.TrimSpace(a.newRuleName)
				if name == "" {
					name = i18n.Tf("cfg.defaultRuleName", len(a.draft.Rules)+1)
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
			u.Text(c, i18n.T("cfg.rulesEmpty")).FontSize(12).TextColor(u.Hex(muted))
		}

		noSwitchLabel := i18n.T("cfg.ruleNoSwitch")
		for i := range a.draft.Rules {
			r := &a.draft.Rules[i]
			rk := fmt.Sprintf("cfg-r-%d-", i)
			u.Column(c).FillWidth().Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(6).Padding(8, 10).Gap(6).Children(func() {
				u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
					if u.Checkbox(c.Key(rk+"en"), &r.Enabled, i18n.T("cfg.ruleEnabled")).Changed() {
						a.draftDirty = true
					}
					if u.TextInput(c.Key(rk+"name"), &r.Name).Width(150).Changed() {
						a.draftDirty = true
					}
					if u.Checkbox(c.Key(rk+"poll"), &r.OnlyPollMode, i18n.T("cfg.ruleOnlyPoll")).Changed() {
						a.draftDirty = true
					}
					u.Spacer(c)
					if u.Button(c.Key(rk+"del"), i18n.T("cfg.del")).Clicked() {
						a.draft.Rules = append(a.draft.Rules[:i], a.draft.Rules[i+1:]...)
						a.draftDirty = true
						return
					}
				})
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, i18n.T("cfg.ruleMatch")).FontSize(11).TextColor(u.Hex(muted))
					if u.Select(c.Key(rk+"mk"), &r.MatchKind, []string{protocol.MatchExact, protocol.MatchPrefix}).Width(80).Changed() {
						a.draftDirty = true
					}
					if u.Select(c.Key(rk+"enc"), &r.Encoding, []string{"ascii", "hex"}).Width(72).Changed() {
						a.draftDirty = true
					}
					if u.TextInput(c.Key(rk+"pat"), &r.Pattern).Placeholder(i18n.T("cfg.rulePatternPh")).Grow(1).MinWidth(80).Changed() {
						a.draftDirty = true
					}
					if u.Checkbox(c.Key(rk+"crlf"), &r.IgnoreCRLF, i18n.T("cfg.ruleIgnoreCRLF")).Changed() {
						a.draftDirty = true
					}
				})
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, i18n.T("cfg.ruleReply")).FontSize(11).TextColor(u.Hex(muted))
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
						if u.TextInput(c.Key(rk+"rval"), &r.ReplyValue).Placeholder(i18n.T("cfg.ruleReplyValPh")).Grow(1).MinWidth(100).Changed() {
							a.draftDirty = true
						}
					}
					u.Text(c, i18n.T("cfg.ruleSwitchMode")).FontSize(11).TextColor(u.Hex(muted))
					swOpts := append([]string{noSwitchLabel}, modeIDs...)
					curSw := r.SwitchModeID
					if curSw == "" {
						curSw = noSwitchLabel
					}
					if u.Select(c.Key(rk+"sw"), &curSw, swOpts).Width(116).Changed() {
						if curSw == noSwitchLabel {
							r.SwitchModeID = ""
						} else {
							r.SwitchModeID = curSw
						}
						a.draftDirty = true
					}
				})
				u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
					u.Text(c, i18n.T("cfg.ruleNote")).FontSize(11).TextColor(u.Hex(muted))
					if u.TextInput(c.Key(rk+"note"), &r.Note).Placeholder(i18n.T("cfg.ruleNotePh")).Grow(1).MinWidth(80).Changed() {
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
		Name:        i18n.T("cfg.newPresetName"),
		Description: i18n.T("cfg.newPresetDesc"),
		Serial:      protocol.SerialConfig{BaudRate: 9600, DataBits: 8, Parity: "none", StopBits: 1},
		Variables: []protocol.Variable{
			{Key: "value", Label: i18n.T("cfg.newPresetVar"), Type: protocol.VarNumber, Default: 1, Min: 0, Max: 1000, Step: 1, Decimals: 2, Zeroable: true},
		},
		Modes: []protocol.WorkMode{
			{
				ID: "send", Name: i18n.T("cfg.newPresetMode"), Kind: protocol.ModeInterval, IntervalMs: 1000,
				Segments: []protocol.Segment{
					{Label: i18n.T("cfg.newPresetVar"), Kind: protocol.SegDecimalText, VarKey: "value", Decimals: 2, Align: protocol.AlignRight, Pad: protocol.PadSpace},
					{Label: i18n.T("cfg.newPresetTail"), Kind: protocol.SegFixed, Encoding: "hex", Value: "0D 0A"},
				},
			},
		},
		Rules: []protocol.ResponseRule{},
	}
	if a.store != nil {
		if err := a.store.Save(p); err != nil {
			a.setNotice(i18n.Tf("cfg.createFail", err.Error()), true)
			return
		}
	}
	a.presets = append(a.presets, p)
	a.loadDraft(p.ID)
	a.setNotice(i18n.Tf("cfg.created", p.Name), false)
}

func (a *App) duplicatePreset() {
	cp := a.draft.Clone()
	cp.ID = preset.GenerateID(cp.Name + "-copy")
	cp.Name = cp.Name + i18n.T("cfg.copySuffix")
	cp.Builtin = false
	if a.store != nil {
		if err := a.store.Save(cp); err != nil {
			a.setNotice(i18n.Tf("cfg.dupFail", err.Error()), true)
			return
		}
	}
	a.presets = append(a.presets, cp)
	a.loadDraft(cp.ID)
	a.setNotice(i18n.Tf("cfg.dupDone", cp.Name), false)
}

func (a *App) deleteDraftPreset() {
	if len(a.presets) <= 1 {
		return
	}
	r, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.window, Title: i18n.T("cfg.delDialogTitle"), Type: mygo.MessageWarning,
		Message:       i18n.Tf("cfg.delDialogMsg", a.draft.Name),
		Detail:        i18n.T("cfg.delDialogDetail"),
		Buttons:       []string{i18n.T("close.btnCancel"), i18n.T("cfg.confirmDelete")},
		DefaultButton: 0, CancelButton: 0,
	})
	if err != nil || r.Button != 1 {
		return
	}
	id := a.draft.ID
	if a.store != nil {
		if err := a.store.Delete(id); err != nil {
			a.setNotice(i18n.Tf("cfg.delFail", err.Error()), true)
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
	a.setNotice(i18n.Tf("cfg.delDone", id), false)
}

func (a *App) saveDraft() {
	if strings.TrimSpace(a.draft.Name) == "" {
		a.setNotice(i18n.T("cfg.nameRequired"), true)
		return
	}
	if a.store != nil {
		if err := a.store.Save(a.draft); err != nil {
			a.setNotice(i18n.Tf("cfg.saveFail", err.Error()), true)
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
	a.setNotice(i18n.Tf("cfg.saved", a.draft.Name), false)
}

func (a *App) importPreset() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  a.window,
		Title:   i18n.T("cfg.importTitle"),
		Filters: []mygo.FileFilter{{Name: i18n.T("cfg.jsonFilter"), Extensions: []string{"json"}}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	if a.store == nil {
		return
	}
	p, err := a.store.ImportFile(paths[0])
	if err != nil {
		a.setNotice(i18n.Tf("cfg.importFail", err.Error()), true)
		return
	}
	a.presets = append(a.presets, p)
	a.loadDraft(p.ID)
	a.setNotice(i18n.Tf("cfg.importDone", p.Name), false)
}

func (a *App) exportPreset() {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.window,
		Title:       i18n.T("cfg.exportTitle"),
		DefaultPath: a.draft.ID + ".json",
		Filters:     []mygo.FileFilter{{Name: i18n.T("cfg.jsonFilter"), Extensions: []string{"json"}}},
	})
	if err != nil || path == "" || a.store == nil {
		return
	}
	if err := a.store.ExportFile(path, a.draft); err != nil {
		a.setNotice(i18n.Tf("cfg.exportFail", err.Error()), true)
		return
	}
	a.setNotice(i18n.Tf("cfg.exportDone", path), false)
}

func (a *App) restoreBuiltins() {
	if a.store == nil {
		return
	}
	if err := a.store.RestoreBuiltins(); err != nil {
		a.setNotice(i18n.Tf("cfg.restoreFail", err.Error()), true)
		return
	}
	list, err := a.store.LoadAll()
	if err != nil {
		a.setNotice(i18n.Tf("cfg.reloadFail", err.Error()), true)
		return
	}
	a.presets = list
	a.loadDraft(preset.DahuaPresetID)
	if a.selectedPreset == preset.DahuaPresetID {
		a.selectRunPreset(preset.DahuaPresetID)
	}
	a.setNotice(i18n.T("cfg.restoreDone"), false)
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
