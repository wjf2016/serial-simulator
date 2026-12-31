package ui

import (
	"fmt"
	"strconv"
	"strings"

	u "github.com/egoist/mygo/ui"

	"serial-simulator/internal/i18n"
	"serial-simulator/internal/protocol"
)

func (a *App) viewRunTab(c *u.Context) {
	p := a.currentPreset()
	if p == nil {
		u.Text(c, i18n.T("run.noPreset")).TextColor(u.Hex(muted))
		return
	}
	activeMode := p.ModeByID(a.activeModeID)

	u.Row(c).FillWidth().Grow(1).MinHeight(0).Gap(14).Children(func() {
		// 左栏：连接、模式、变量、测试辅助
		u.Scroll(c.Key("run-left-scroll")).Width(455).FillHeight().Children(func() {
			u.Column(c).FillWidth().Gap(10).Padding(0, 4, 0, 0).Children(func() {
				a.runConnectionCard(c, p)
				a.runModeCard(c, p, activeMode)
				a.runVariablesCard(c, p)
				a.runTestToolsCard(c, activeMode)
			})
		})

		// 右栏：当前输出帧实时预览 + 实时收发日志
		u.Column(c).Grow(1).MinWidth(0).FillHeight().Gap(10).Children(func() {
			a.runPreviewCard(c, p, activeMode)
			a.runLogCard(c)
		})
	})
}

func (a *App) runConnectionCard(c *u.Context, p *protocol.Preset) {
	running := a.engine.IsRunning()
	sectionCard(c, i18n.T("run.connTitle"), func() {
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			options := make([]string, 0, len(a.ports))
			selectedLabel := ""
			labelToName := make(map[string]string, len(a.ports))
			for _, pt := range a.ports {
				options = append(options, pt.Label)
				labelToName[pt.Label] = pt.Name
				if pt.Name == a.selectedPort {
					selectedLabel = pt.Label
				}
			}
			if len(options) == 0 {
				options = []string{i18n.T("run.noPorts")}
				selectedLabel = options[0]
			}
			if u.Select(c.Key("run-port"), &selectedLabel, options).Disabled(running || a.busy || len(a.ports) == 0).Grow(1).MinWidth(0).Changed() {
				if name, ok := labelToName[selectedLabel]; ok {
					a.selectedPort = name
				}
			}
			if u.Button(c.Key("run-refresh-ports"), i18n.T("run.refresh")).Disabled(running || a.busy).Clicked() {
				a.refreshPorts()
			}
			if u.Button(c.Key("run-goto-vcom"), i18n.T("run.vcomBtn")).Disabled(a.busy).Clicked() {
				a.tab = vcomTab
				a.refreshVCom()
			}
		})

		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			serialDesc := i18n.Tf("run.serialParams", p.Serial.BaudRate, p.Serial.DataBits, a.parityLabel(p.Serial.Parity), p.Serial.StopBits)
			u.Text(c, serialDesc).FontSize(12).TextColor(u.Hex(muted)).Grow(1)

			if running {
				if u.Button(c.Key("run-stop"), i18n.T("run.disconnect")).Clicked() {
					a.engine.Stop()
					a.setNotice(i18n.T("run.disconnected"), false)
				}
			} else {
				if u.PrimaryButton(c.Key("run-start"), i18n.T("run.start")).Background(u.Hex(accent)).
					Disabled(a.busy || a.selectedPort == "").Clicked() {
					a.syncEngine()
					if err := a.engine.Start(a.selectedPort, p.Serial); err != nil {
						a.setNotice(err.Error(), true)
					} else {
						a.setNotice(i18n.Tf("run.started", a.selectedPort, p.Name), false)
					}
				}
			}
		})
	})
}

func (a *App) runModeCard(c *u.Context, p *protocol.Preset, activeMode *protocol.WorkMode) {
	running := a.engine.IsRunning()
	sectionCard(c, i18n.T("run.modeCardTitle"), func() {
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, i18n.T("run.presetLabel")).Width(58).FontSize(12).TextColor(u.Hex(muted))
			presetNames := make([]string, 0, len(a.presets))
			nameToID := make(map[string]string, len(a.presets))
			selectedName := ""
			for _, pr := range a.presets {
				label := pr.Name
				if _, exists := nameToID[label]; exists {
					label = pr.Name + " (" + pr.ID + ")"
				}
				presetNames = append(presetNames, label)
				nameToID[label] = pr.ID
				if pr.ID == p.ID {
					selectedName = label
				}
			}
			if u.Select(c.Key("run-preset"), &selectedName, presetNames).Disabled(running).Grow(1).MinWidth(0).Changed() {
				if id, ok := nameToID[selectedName]; ok && id != a.selectedPreset {
					a.selectRunPreset(id)
					a.setNotice(i18n.Tf("run.presetSwitched", selectedName), false)
				}
			}
		})

		u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
			u.Text(c, i18n.T("run.modeLabel")).Width(58).FontSize(12).TextColor(u.Hex(muted))
			modeNames := make([]string, 0, len(p.Modes))
			nameToMode := make(map[string]string, len(p.Modes))
			selectedModeName := ""
			for _, m := range p.Modes {
				label := m.Name
				if _, exists := nameToMode[label]; exists {
					label = m.Name + " (" + m.ID + ")"
				}
				modeNames = append(modeNames, label)
				nameToMode[label] = m.ID
				if activeMode != nil && m.ID == activeMode.ID {
					selectedModeName = label
				}
			}
			if len(modeNames) == 0 {
				modeNames = []string{i18n.T("run.noModes")}
				selectedModeName = modeNames[0]
			}
			if u.Select(c.Key("run-mode"), &selectedModeName, modeNames).Disabled(len(p.Modes) == 0).Grow(1).MinWidth(0).Changed() {
				if id, ok := nameToMode[selectedModeName]; ok {
					a.activeModeID = id
					a.syncEngine()
				}
			}
		})

		if activeMode != nil {
			kindText := modeKindLabel(activeMode.Kind)
			if activeMode.Kind == protocol.ModeInterval || activeMode.Kind == protocol.ModeStable {
				kindText += i18n.Tf("run.intervalSuffix", activeMode.IntervalMs)
			}
			u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
				u.Text(c, kindText).FontSize(11).TextColor(u.Hex(accent)).Background(u.Hex("#E7F0FA")).Radius(4).Padding(2, 7)
				if activeMode.Description != "" {
					u.Text(c, activeMode.Description).FontSize(11).TextColor(u.Hex(muted)).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(activeMode.Description)
				}
			})
		}
	})
}

func (a *App) runVariablesCard(c *u.Context, p *protocol.Preset) {
	drift := 0.0
	if a.driftOn {
		drift = a.driftValue
	}
	evalVals, evalWarns := protocol.EvalVariables(p.Variables, a.varInputs, drift)

	sectionCard(c, i18n.T("run.varsTitle"), func() {
		if len(p.Variables) == 0 {
			u.Text(c, i18n.T("run.noVars")).FontSize(12).TextColor(u.Hex(muted))
			return
		}
		for _, v := range p.Variables {
			if v.Type == protocol.VarComputed {
				val := evalVals[v.Key]
				fmtStr := "%." + strconv.Itoa(v.Decimals) + "f"
				disp := fmt.Sprintf(fmtStr, val)
				if v.Unit != "" {
					disp += " " + v.Unit
				}
				u.Row(c).FillWidth().Background(u.Hex("#F3F7FC")).Radius(6).Padding(7, 10).AlignItems(u.Center).Gap(8).Children(func() {
					u.Text(c, v.Label).FontSize(12).Bold().TextColor(u.Hex(ink))
					u.Text(c, i18n.Tf("run.computedFormula", v.Formula)).FontSize(11).TextColor(u.Hex(muted)).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
					u.Text(c, disp).FontSize(14).Bold().TextColor(u.Hex(accent))
				})
				continue
			}

			cur := a.varInputs[v.Key]
			lo, hi, step := v.Min, v.Max, v.Step
			if lo == 0 && hi == 0 {
				lo, hi = -100000, 100000
			}
			if step <= 0 {
				step = 1
			}
			u.Column(c).FillWidth().Gap(4).Children(func() {
				u.Row(c).FillWidth().AlignItems(u.Center).Gap(6).Children(func() {
					label := v.Label
					if v.Unit != "" {
						label += " (" + v.Unit + ")"
					}
					u.Text(c, label).Width(100).FontSize(12).Bold().TextColor(u.Hex(ink)).SingleLine().Ellipsis("…")
					if u.NumberInput(c.Key("var-"+p.ID+"-"+v.Key), &cur, lo, hi, step).Grow(1).MinWidth(80).Changed() {
						a.varInputs[v.Key] = cur
						a.onVariableChanged(v)
					}
					if v.Zeroable {
						if u.Button(c.Key("zero-"+p.ID+"-"+v.Key), i18n.T("run.zeroBtn")).Clicked() {
							a.varInputs[v.Key] = 0
							a.onVariableChanged(v)
						}
					}
				})
				if len(v.QuickValues) > 0 {
					u.Row(c).FillWidth().Gap(4).AlignItems(u.Center).Children(func() {
						u.Text(c, i18n.T("run.quickPrefix")).FontSize(11).TextColor(u.Hex(muted)).Width(44)
						for idx, qv := range v.QuickValues {
							qText := strconv.FormatFloat(qv, 'f', v.Decimals, 64)
							if u.Button(c.Key(fmt.Sprintf("qv-%s-%s-%d", p.ID, v.Key, idx)), qText).Padding(2, 8).FontSize(11).Clicked() {
								a.varInputs[v.Key] = qv
								a.onVariableChanged(v)
							}
						}
					})
				}
			})
		}

		for _, w := range evalWarns {
			u.Text(c, "⚠ "+w).FontSize(11).TextColor(u.Hex(errRed))
		}
	})
}

func (a *App) onVariableChanged(v protocol.Variable) {
	a.syncEngine()
	if v.AffectsStab && a.autoStab && a.autoStabMs > 0 {
		a.stable = false
		a.syncEngine()
		a.engine.BumpUnstable(nil)
	}
}

func (a *App) runTestToolsCard(c *u.Context, activeMode *protocol.WorkMode) {
	sectionCard(c, i18n.T("run.testTitle"), func() {
		u.Row(c).FillWidth().AlignItems(u.Center).Gap(8).Children(func() {
			if u.Checkbox(c.Key("run-stable"), &a.stable, i18n.T("run.stableCheck")).Changed() {
				a.engine.SetStable(a.stable)
				a.syncEngine()
			}
			stateText, stateColor, stateBg := i18n.T("run.stableOn"), okGreen, okBg
			if !a.stable {
				stateText, stateColor, stateBg = i18n.T("run.stableOff"), warnAmber, warnBg
			}
			u.Text(c, stateText).FontSize(11).Bold().TextColor(u.Hex(stateColor)).Background(u.Hex(stateBg)).Radius(4).Padding(2, 7)
		})

		u.Row(c).FillWidth().AlignItems(u.Center).Gap(6).Children(func() {
			if u.Checkbox(c.Key("run-auto-stab"), &a.autoStab, i18n.T("run.autoStab")).Changed() {
				a.syncEngine()
			}
			if u.NumberInput(c.Key("run-auto-stab-ms"), &a.autoStabMs, 100, 10000, 100).Disabled(!a.autoStab).Changed() {
				a.syncEngine()
			}
		})

		u.Row(c).FillWidth().AlignItems(u.Center).Gap(6).Children(func() {
			if u.Checkbox(c.Key("run-drift"), &a.driftOn, i18n.T("run.driftCheck")).Changed() {
				a.syncEngine()
			}
			if u.NumberInput(c.Key("run-drift-val"), &a.driftValue, -5, 5, 0.005).Disabled(!a.driftOn).Changed() {
				a.syncEngine()
			}
		})

		u.Row(c).FillWidth().AlignItems(u.Center).Gap(8).Children(func() {
			canSend := a.engine.IsRunning() && activeMode != nil && len(activeMode.Segments) > 0
			if u.Button(c.Key("run-send-once"), i18n.T("run.sendOnce")).Disabled(!canSend).Clicked() {
				a.syncEngine()
				if err := a.engine.SendOnce(); err != nil {
					a.setNotice(err.Error(), true)
				} else {
					a.setNotice(i18n.T("run.sendOnceDone"), false)
				}
			}
			u.Text(c, i18n.T("run.sendOnceHint")).FontSize(11).TextColor(u.Hex(muted)).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		})
	})
}

func (a *App) runPreviewCard(c *u.Context, p *protocol.Preset, activeMode *protocol.WorkMode) {
	u.Column(c).FillWidth().Background(u.Hex("#F7FAFE")).Border(1, u.Hex(border)).Radius(8).Padding(11, 13).Gap(6).Children(func() {
		u.Row(c).FillWidth().AlignItems(u.Center).Gap(8).Children(func() {
			u.Text(c, i18n.T("run.previewTitle")).FontSize(13).Bold().TextColor(u.Hex(ink)).Grow(1)
			if activeMode == nil || len(activeMode.Segments) == 0 {
				u.Text(c, i18n.T("run.previewZero")).FontSize(11).TextColor(u.Hex(muted))
				return
			}
			drift := 0.0
			if a.driftOn {
				drift = a.driftValue
			}
			vals, _ := protocol.EvalVariables(p.Variables, a.varInputs, drift)
			frame, _ := protocol.BuildFrameWithState(activeMode.Segments, vals, a.stable)
			u.Text(c, i18n.Tf("run.previewBytes", len(frame))).FontSize(11).Bold().TextColor(u.Hex(accent)).Background(u.Hex("#E7F0FA")).Radius(4).Padding(2, 7)
		})

		if activeMode == nil || len(activeMode.Segments) == 0 {
			u.Text(c, i18n.T("run.previewEmpty")).FontSize(12).TextColor(u.Hex(muted))
			return
		}
		drift := 0.0
		if a.driftOn {
			drift = a.driftValue
		}
		vals, evalWarns := protocol.EvalVariables(p.Variables, a.varInputs, drift)
		frame, frameWarns := protocol.BuildFrameWithState(activeMode.Segments, vals, a.stable)
		txtPreview := protocol.FormatReadable(frame)
		hexPreview := protocol.FormatHex(frame)

		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.Text(c, "TXT").Width(34).FontSize(11).Bold().TextColor(u.Hex(muted))
			u.TextInput(c.Key("prev-txt"), &txtPreview).ReadOnly(true).Grow(1).MinWidth(0).FontSize(12)
		})
		u.Row(c).FillWidth().Gap(6).AlignItems(u.Center).Children(func() {
			u.Text(c, "HEX").Width(34).FontSize(11).Bold().TextColor(u.Hex(muted))
			u.TextInput(c.Key("prev-hex"), &hexPreview).ReadOnly(true).Grow(1).MinWidth(0).FontSize(12)
		})
		for _, w := range append(evalWarns, frameWarns...) {
			u.Text(c, "⚠ "+w).FontSize(11).TextColor(u.Hex(warnAmber))
		}
	})
}

func (a *App) runLogCard(c *u.Context) {
	entries := a.engine.Logs()
	u.Column(c).FillWidth().Grow(1).MinHeight(0).Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(8).Padding(11, 13).Gap(7).Children(func() {
		u.Row(c).FillWidth().AlignItems(u.Center).Gap(8).Children(func() {
			u.Text(c, i18n.T("log.title")).FontSize(13).Bold().TextColor(u.Hex(ink))
			u.Segmented(c.Key("log-dir"), &a.logFilterDir, i18n.T("log.filterAll"), "TX", "RX")
			u.Checkbox(c.Key("log-hex"), &a.logHex, i18n.T("log.hexDisplay"))
			u.Spacer(c)
			if u.Button(c.Key("log-export"), i18n.T("log.export")).Disabled(len(entries) == 0).Clicked() {
				a.exportLogs()
			}
			if u.Button(c.Key("log-clear"), i18n.T("log.clear")).Disabled(len(entries) == 0).Clicked() {
				a.engine.ClearLogs()
				a.setNotice(i18n.T("log.cleared"), false)
			}
		})

		logText := a.formatLogsText(entries)
		u.TextArea(c.Key("run-log-area"), &logText).Label(i18n.T("log.title")).FillWidth().Grow(1).MinHeight(120).ReadOnly(true).FontSize(12)
		u.Text(c, i18n.Tf("log.countHint", len(entries))).FontSize(11).TextColor(u.Hex(muted))
	})
}

func sectionCard(c *u.Context, title string, body func()) {
	u.Column(c).FillWidth().Background(u.Hex("#F9FBFD")).Border(1, u.Hex(border)).Radius(8).Padding(10, 12).Gap(7).Children(func() {
		u.Text(c, title).FontSize(13).Bold().TextColor(u.Hex(ink))
		body()
	})
}

func modeKindLabel(kind string) string {
	switch kind {
	case protocol.ModeOff:
		return i18n.T("mode.off")
	case protocol.ModeInterval:
		return i18n.T("mode.interval")
	case protocol.ModeStable:
		return i18n.T("mode.stable")
	case protocol.ModePoll:
		return i18n.T("mode.poll")
	default:
		return kind
	}
}

func parseQuickValues(raw string) []float64 {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == ' ' || r == ';' || r == '；'
	})
	var out []float64
	for _, pt := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(pt), 64)
		if err == nil {
			out = append(out, v)
		}
	}
	return out
}
