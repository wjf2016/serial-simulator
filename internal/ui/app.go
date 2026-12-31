// Package ui 实现串口设备模拟器的 MyGo 原生三页桌面界面。
package ui

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	u "github.com/egoist/mygo/ui"

	"serial-simulator/internal/i18n"
	"serial-simulator/internal/preset"
	"serial-simulator/internal/protocol"
	"serial-simulator/internal/serialio"
	"serial-simulator/internal/settings"
	"serial-simulator/internal/vcom"
)

const (
	runTab = iota
	configTab
	vcomTab
)

const (
	background = "#F4F7FB"
	headerBg   = "#193655"
	headerSub  = "#D4E4F5"
	ink        = "#20395B"
	muted      = "#546A83"
	accent     = "#246BB3"
	border     = "#D5DFEC"
	surface    = "#E9EFF7"
	paper      = "#FFFFFF"
	okGreen    = "#1E7E45"
	okBg       = "#E7F6EC"
	warnAmber  = "#9A5B08"
	warnBg     = "#FFF5E5"
	errRed     = "#A93332"
	errBg      = "#FCECEC"
)

// App 管理串口设备模拟器的全部界面状态与后台协作。
type App struct {
	window   *mygo.Window
	tray     *mygo.Tray
	trayIcon []byte
	settings settings.Settings
	quitting bool
	admin    bool
	tab      int
	busy     bool

	notice      string
	noticeError bool

	store   *preset.Store
	presets []protocol.Preset
	engine  *serialio.Engine

	// 模拟运行页状态
	ports          []serialio.PortInfo
	selectedPort   string // 实际端口名，如 "COM3"
	selectedPreset string // 预设 ID
	activeModeID   string
	varInputs      map[string]float64
	stable         bool
	autoStab       bool
	autoStabMs     float64
	driftOn        bool
	driftValue     float64
	logHex         bool
	logFilterDir   int // 0=全部 1=TX 2=RX

	// 设备配置页状态
	editPresetID  string
	draft         protocol.Preset
	draftDirty    bool
	editModeIdx   int
	editSection   int // 0=基础与变量 1=模式与积木 2=应答规则
	newVarKey     string
	newVarLabel   string
	newModeName   string
	newRuleName   string

	// 虚拟串口页状态
	vcomStatus  vcom.Status
	vcomLoaded  bool
	newPairA    string
	newPairB    string

	// 引擎刷新节流
	repaintQueued atomic.Bool
}

// New 创建 UI App 实例。
func New(admin bool, trayIcon []byte) *App {
	store, _ := preset.NewDefaultStore()
	a := &App{
		admin:      admin,
		trayIcon:   trayIcon,
		settings:   settings.Load(),
		store:      store,
		varInputs:  map[string]float64{},
		stable:     true,
		autoStab:   true,
		autoStabMs: 800,
		driftValue: -0.020,
		newPairA:   "COM10",
		newPairB:   "COM11",
	}
	a.engine = serialio.NewEngine(a.scheduleRepaint)
	a.loadPresetsInitial()
	return a
}

// Start 在窗口就绪后执行初始刷新并挂接托盘与关闭行为。
func (a *App) Start(w *mygo.Window) {
	a.window = w
	a.setupTray()
	w.OnClose(a.handleWindowClose)
	a.refreshPorts()
	a.refreshVCom()
}

func (a *App) buildTrayMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: i18n.T("app.trayShow"),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.showMainWindow() },
		},
		{Type: mygo.MenuItemSeparator},
		{
			Label: i18n.T("app.trayQuit"),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.forceQuit() },
		},
	})
}

func (a *App) setupTray() {
	t, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "serial-simulator",
		Icon:    a.trayIcon,
		ToolTip: i18n.T("app.title"),
		Menu:    a.buildTrayMenu(),
	})
	if err != nil {
		return
	}
	t.OnClick(func() { a.showMainWindow() })
	a.tray = t
}

func (a *App) switchLanguage(pref string) {
	a.settings.Language = i18n.NormalizePreference(pref)
	i18n.SetPreference(a.settings.Language)
	if err := settings.Save(a.settings); err != nil {
		a.setNotice(i18n.Tf("notice.savePrefFail", err.Error()), true)
	} else {
		a.setNotice(i18n.T("notice.langSwitched"), false)
	}
	if a.window != nil {
		a.window.SetTitle(i18n.T("app.title"))
	}
	if a.tray != nil {
		a.tray.SetToolTip(i18n.T("app.title"))
		a.tray.SetMenu(a.buildTrayMenu())
	}
	if !a.engine.IsRunning() && !a.busy {
		a.refreshPorts()
	}
}

func (a *App) showMainWindow() {
	if a.window == nil {
		return
	}
	if a.window.IsMinimized() {
		a.window.Restore()
	}
	a.window.Show()
	a.window.Focus()
	a.window.Invalidate()
}

func (a *App) forceQuit() {
	a.quitting = true
	a.engine.Stop()
	if a.tray != nil {
		a.tray.Destroy()
		a.tray = nil
	}
	mygo.App.Quit()
}

func (a *App) handleWindowClose(e *mygo.CloseEvent) {
	if a.quitting {
		return
	}
	switch a.settings.CloseAction {
	case settings.CloseMinimize:
		e.PreventDefault()
		a.window.Hide()
		return
	case settings.CloseQuit:
		a.quitting = true
		a.engine.Stop()
		if a.tray != nil {
			a.tray.Destroy()
			a.tray = nil
		}
		return
	}

	// 首次点击关闭：询问是否最小化到系统通知栏
	e.PreventDefault()
	r, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:        a.window,
		Title:         i18n.T("close.title"),
		Type:          mygo.MessageQuestion,
		Message:       i18n.T("close.message"),
		Detail:        i18n.T("close.detail"),
		Buttons:       []string{i18n.T("close.btnMinimize"), i18n.T("close.btnQuit"), i18n.T("close.btnCancel")},
		DefaultButton: 0,
		CancelButton:  2,
		CheckboxLabel: i18n.T("close.rememberCheck"),
	})
	if err != nil || r.Button == 2 {
		return
	}
	if r.Button == 0 {
		if r.CheckboxChecked {
			a.settings.CloseAction = settings.CloseMinimize
			_ = settings.Save(a.settings)
		}
		a.window.Hide()
		a.window.Invalidate()
		return
	}
	// 直接退出
	if r.CheckboxChecked {
		a.settings.CloseAction = settings.CloseQuit
		_ = settings.Save(a.settings)
	}
	a.forceQuit()
}

func (a *App) scheduleRepaint() {
	if a.window == nil {
		return
	}
	if !a.repaintQueued.CompareAndSwap(false, true) {
		return
	}
	mygo.RunOnMain(func() {
		a.repaintQueued.Store(false)
		_, _, st := a.engine.Stats()
		a.stable = st
		if a.engine.IsRunning() {
			if mid := a.engine.ActiveModeID(); mid != "" {
				a.activeModeID = mid
			}
		}
		a.window.Invalidate()
	})
}

func (a *App) loadPresetsInitial() {
	var list []protocol.Preset
	var err error
	if a.store != nil {
		list, err = a.store.LoadAll()
	}
	if err != nil || len(list) == 0 {
		list = preset.BuiltinPresets()
		if err != nil {
			a.setNotice(i18n.Tf("notice.fallbackBuilt", err.Error()), true)
		}
	}
	a.presets = list
	if len(a.presets) > 0 {
		a.selectRunPreset(a.presets[0].ID)
		a.loadDraft(a.presets[0].ID)
	}
}

func (a *App) currentPreset() *protocol.Preset {
	for i := range a.presets {
		if a.presets[i].ID == a.selectedPreset {
			return &a.presets[i]
		}
	}
	if len(a.presets) > 0 {
		return &a.presets[0]
	}
	return nil
}

func (a *App) selectRunPreset(id string) {
	a.selectedPreset = id
	p := a.currentPreset()
	if p == nil {
		return
	}
	// 默认选中第一个主动发送模式，否则选第一个模式
	a.activeModeID = ""
	for _, m := range p.Modes {
		if m.Kind == protocol.ModeInterval {
			a.activeModeID = m.ID
			break
		}
	}
	if a.activeModeID == "" && len(p.Modes) > 0 {
		a.activeModeID = p.Modes[0].ID
	}
	a.varInputs = map[string]float64{}
	for _, v := range p.Variables {
		if v.Type != protocol.VarComputed {
			a.varInputs[v.Key] = v.Default
		}
	}
	a.stable = true
	a.syncEngine()
}

func (a *App) syncEngine() {
	p := a.currentPreset()
	if p == nil || a.engine == nil {
		return
	}
	a.engine.UpdateState(*p, a.activeModeID, a.varInputs, a.stable, a.autoStab, int(a.autoStabMs), a.driftOn, a.driftValue)
}

func (a *App) setNotice(s string, failed bool) {
	a.notice = s
	a.noticeError = failed
}

func perform[T any](a *App, pending string, work func() (T, error), done func(T, error)) {
	a.busy = true
	a.setNotice(pending, false)
	go func() {
		data, err := work()
		mygo.RunOnMain(func() {
			a.busy = false
			a.setNotice("", false)
			done(data, err)
			if a.window != nil {
				a.window.Invalidate()
			}
		})
	}()
}

// View 绘制主窗口视图。
func (a *App) View(c *u.Context) {
	theme := *u.LightTheme()
	theme.Background = u.Hex(paper)
	theme.Surface = u.Hex(surface)
	theme.Border = u.Hex(border)
	theme.Font = "Microsoft YaHei UI"
	theme.FontSize = 13
	theme.Radius = 6
	c.SetTheme(&theme)

	u.Box(c).Fill().Background(u.Hex(background)).Font(theme.Font).Children(func() {
		u.Column(c).Fill().Padding(18, 22).Gap(10).Children(func() {
			a.header(c)
			a.tabBar(c)
			u.Column(c).FillWidth().Grow(1).MinHeight(0).Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(9).
				Padding(14, 16).Gap(10).Children(func() {
				switch a.tab {
				case runTab:
					a.viewRunTab(c)
				case configTab:
					a.viewConfigTab(c)
				case vcomTab:
					a.viewVComTab(c)
				}
			})
			a.footer(c)
		})
	})
}

func (a *App) header(c *u.Context) {
	u.Row(c).FillWidth().Background(u.Hex(headerBg)).Radius(9).Padding(13, 18).Gap(14).AlignItems(u.Center).Children(func() {
		u.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			u.Text(c, i18n.T("app.title")).FontSize(21).Bold().TextColor(u.Hex(paper))
			u.Text(c, i18n.T("app.subtitle")).FontSize(12).TextColor(u.Hex(headerSub))
		})
		if a.engine.IsRunning() {
			u.Text(c, i18n.Tf("app.running", a.engine.CurrentPort())).FontSize(12).Bold().TextColor(u.Hex("#E7F6EC")).
				Background(u.Hex("#1E7E45")).Radius(6).Padding(6, 11)
		}
		if a.admin {
			u.Text(c, i18n.T("app.adminMode")).FontSize(12).TextColor(u.Hex(paper)).Background(u.Hex("#285179")).Radius(6).Padding(6, 11)
		} else {
			if u.Button(c.Key("relaunch-admin"), i18n.T("app.relaunchAdmin")).Disabled(a.busy).Clicked() {
				if err := vcom.RelaunchAdmin(a.window.NativeHandle()); err != nil {
					a.setNotice(i18n.Tf("app.relaunchFailed", err.Error()), true)
				} else {
					a.engine.Stop()
					mygo.App.Quit()
				}
			}
		}
	})
}

func (a *App) tabBar(c *u.Context) {
	u.Row(c).FillWidth().AlignItems(u.Center).Gap(12).Children(func() {
		if u.Segmented(c.Key("main-tabs"), &a.tab, i18n.T("tab.run"), i18n.T("tab.config"), i18n.T("tab.vcom")).Disabled(a.busy).Changed() {
			if a.tab == vcomTab {
				a.refreshVCom()
			}
			if a.tab == runTab {
				a.refreshPorts()
			}
		}
		presetDir := ""
		if a.store != nil {
			presetDir = a.store.Dir
		}
		hint := i18n.T("tab.hintDefault")
		if p := a.currentPreset(); p != nil {
			hint = i18n.Tf("tab.hintPreset", p.Name, p.Serial.BaudRate, p.Serial.DataBits, a.parityLabel(p.Serial.Parity), p.Serial.StopBits)
		}
		if a.tab == configTab && presetDir != "" {
			hint = i18n.Tf("tab.hintPresetDir", presetDir)
		} else if a.tab == vcomTab {
			hint = i18n.Tf("tab.hintVCom", vcom.EmbeddedSize()/1024)
		}
		u.Text(c, hint).FontSize(12).TextColor(u.Hex(muted)).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		langAuto := i18n.T("tab.langAuto")
		langZh := i18n.T("tab.langZh")
		langEn := i18n.T("tab.langEn")
		curLangLabel := langAuto
		switch i18n.NormalizePreference(a.settings.Language) {
		case i18n.LangZhCN:
			curLangLabel = langZh
		case i18n.LangEn:
			curLangLabel = langEn
		}
		if u.Select(c.Key("opt-lang"), &curLangLabel, []string{langAuto, langZh, langEn}).Width(138).Changed() {
			switch curLangLabel {
			case langZh:
				a.switchLanguage(i18n.LangZhCN)
			case langEn:
				a.switchLanguage(i18n.LangEn)
			default:
				a.switchLanguage(i18n.LangAuto)
			}
		}
		minToTray := a.settings.CloseAction == settings.CloseMinimize
		if u.Checkbox(c.Key("opt-close-tray"), &minToTray, i18n.T("tab.minToTray")).Changed() {
			if minToTray {
				a.settings.CloseAction = settings.CloseMinimize
			} else {
				a.settings.CloseAction = settings.CloseQuit
			}
			if err := settings.Save(a.settings); err != nil {
				a.setNotice(i18n.Tf("notice.savePrefFail", err.Error()), true)
			} else if minToTray {
				a.setNotice(i18n.T("notice.savedMinTray"), false)
			} else {
				a.setNotice(i18n.T("notice.savedQuit"), false)
			}
		}
	})
}

func (a *App) footer(c *u.Context) {
	u.Row(c).FillWidth().AlignItems(u.Center).Gap(10).Children(func() {
		status := a.notice
		color := muted
		if status == "" {
			status = i18n.T("footer.ready")
		} else if a.noticeError {
			color = errRed
		}
		u.Text(c, status).FontSize(12).TextColor(u.Hex(color)).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(status)
		tx, rx, _ := a.engine.Stats()
		u.Text(c, fmt.Sprintf("TX %d B · RX %d B", tx, rx)).FontSize(11).TextColor(u.Hex(muted))
	})
}

func (a *App) refreshPorts() {
	if a.busy {
		return
	}
	perform(a, i18n.T("footer.scanningPorts"), serialio.ListPorts, func(list []serialio.PortInfo, err error) {
		if err != nil {
			a.setNotice(i18n.Tf("footer.listPortsFail", err.Error()), true)
			return
		}
		a.ports = list
		// 保持已选口，否则默认选中第一个
		found := false
		for _, p := range list {
			if p.Name == a.selectedPort {
				found = true
				break
			}
		}
		if !found {
			if len(list) > 0 {
				a.selectedPort = list[0].Name
			} else {
				a.selectedPort = ""
			}
		}
		used := make([]string, 0, len(list))
		for _, p := range list {
			used = append(used, p.Name)
		}
		if a.newPairA == "" || a.newPairB == "" {
			a.newPairA, a.newPairB = vcom.SuggestFreePair(used)
		}
	})
}

func (a *App) refreshVCom() {
	if a.busy {
		return
	}
	perform(a, i18n.T("footer.checkingVCom"), func() (vcom.Status, error) {
		return vcom.QueryStatus(), nil
	}, func(st vcom.Status, _ error) {
		a.vcomStatus = st
		a.vcomLoaded = true
		var used []string
		for _, p := range a.ports {
			used = append(used, p.Name)
		}
		for _, pair := range st.Pairs {
			used = append(used, pair.PortA, pair.PortB)
		}
		a.newPairA, a.newPairB = vcom.SuggestFreePair(used)
	})
}

func (a *App) formatLogsText(entries []serialio.LogEntry) string {
	if len(entries) == 0 {
		return i18n.T("log.empty")
	}
	var b strings.Builder
	// 最新日志显示在最底部，方便追踪
	for _, e := range entries {
		if a.logFilterDir == 1 && e.Dir != "TX" {
			continue
		}
		if a.logFilterDir == 2 && e.Dir != "RX" {
			continue
		}
		ts := e.Time.Format("15:04:05.000")
		fmt.Fprintf(&b, "[%s] %-3s ", ts, e.Dir)
		if len(e.Raw) > 0 {
			if a.logHex {
				b.WriteString(protocol.FormatHex(e.Raw))
			} else {
				b.WriteString(protocol.FormatReadable(e.Raw))
			}
			fmt.Fprintf(&b, "  (%dB)", len(e.Raw))
		}
		if e.Text != "" {
			if len(e.Raw) > 0 {
				b.WriteString("  # ")
			}
			b.WriteString(e.Text)
		}
		b.WriteByte('\n')
	}
	if b.Len() == 0 {
		return i18n.T("log.emptyFiltered")
	}
	return b.String()
}

func (a *App) exportLogs() {
	logs := a.engine.Logs()
	if len(logs) == 0 {
		a.setNotice(i18n.T("log.noLogsToExport"), false)
		return
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.window,
		Title:       i18n.T("log.exportTitle"),
		DefaultPath: "serial-log-" + time.Now().Format("20060102-150405") + ".txt",
		Filters:     []mygo.FileFilter{{Name: i18n.T("log.exportFilter"), Extensions: []string{"txt", "log"}}},
	})
	if err != nil {
		a.setNotice(i18n.Tf("log.exportFail", err.Error()), true)
		return
	}
	if path == "" {
		return
	}
	content := a.formatLogsText(logs)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		a.setNotice(i18n.Tf("log.writeFail", err.Error()), true)
		return
	}
	a.setNotice(i18n.Tf("log.exportDone", path), false)
}

func (a *App) parityLabel(p string) string {
	switch strings.ToLower(p) {
	case "odd":
		return "O"
	case "even":
		return "E"
	case "mark":
		return "M"
	case "space":
		return "S"
	default:
		return "N"
	}
}
