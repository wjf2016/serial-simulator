// Package serialio 封装串口枚举、收发会话、定时/稳定发送调度与指令应答匹配。
package serialio

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"

	"serial-simulator/internal/i18n"
	"serial-simulator/internal/protocol"
)

// PortInfo 描述一个可用的系统串口。
type PortInfo struct {
	Name  string
	Label string
}

// LogEntry 表示一条收发或系统日志记录。
type LogEntry struct {
	Time time.Time
	Dir  string // TX | RX | SYS | ERR
	Raw  []byte
	Text string
}

// ListPorts 枚举当前系统中的所有串口（按编号排序）。
func ListPorts() ([]PortInfo, error) {
	details, err := enumerator.GetDetailedPortsList()
	seen := map[string]bool{}
	var out []PortInfo

	if err == nil {
		for _, d := range details {
			if d.Name == "" || seen[d.Name] {
				continue
			}
			seen[d.Name] = true
			label := d.Name
			desc := strings.TrimSpace(d.Product)
			if d.IsUSB && desc != "" {
				label = fmt.Sprintf("%s — %s", d.Name, desc)
			} else if d.IsUSB && d.VID != "" {
				label = i18n.Tf("serial.usbLabel", d.Name, d.VID, d.PID)
			}
			out = append(out, PortInfo{Name: d.Name, Label: label})
		}
	}

	if names, nerr := serial.GetPortsList(); nerr == nil {
		for _, n := range names {
			if n == "" || seen[n] {
				continue
			}
			seen[n] = true
			out = append(out, PortInfo{Name: n, Label: n})
		}
	} else if len(out) == 0 && err != nil {
		return nil, nerr
	}

	sort.Slice(out, func(i, j int) bool {
		return compareCOM(out[i].Name, out[j].Name)
	})
	return out, nil
}

func compareCOM(a, b string) bool {
	na, nb := parseCOMNum(a), parseCOMNum(b)
	if na >= 0 && nb >= 0 && na != nb {
		return na < nb
	}
	return a < b
}

func parseCOMNum(name string) int {
	u := strings.ToUpper(strings.TrimSpace(name))
	if !strings.HasPrefix(u, "COM") {
		return -1
	}
	var n int
	if _, err := fmt.Sscanf(u[3:], "%d", &n); err != nil {
		return -1
	}
	return n
}

// Engine 管理单路串口模拟会话及状态机。
type Engine struct {
	mu          sync.Mutex
	port        serial.Port
	portName    string
	running     bool
	stopCh      chan struct{}
	txTriggerCh chan struct{}

	preset         protocol.Preset
	activeModeID   string
	varValues      map[string]float64
	stable         bool
	autoStabEnable bool
	autoStabMs     int
	stabTimer      *time.Timer
	driftEnabled   bool
	driftValue     float64

	txCount int64
	rxCount int64
	logs    []LogEntry
	maxLogs int

	onChange func()
}

// NewEngine 创建一个新的模拟引擎。
func NewEngine(onChange func()) *Engine {
	return &Engine{
		varValues:    map[string]float64{},
		stable:       true,
		autoStabMs:   800,
		driftValue:   -0.020,
		maxLogs:      300,
		onChange:     onChange,
		txTriggerCh:  make(chan struct{}, 1),
	}
}

func (e *Engine) notify() {
	if e.onChange != nil {
		e.onChange()
	}
}

// IsRunning 返回当前是否已打开串口并处于运行态。
func (e *Engine) IsRunning() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.running
}

// CurrentPort 返回当前已连接的串口名。
func (e *Engine) CurrentPort() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.portName
}

// Stats 返回已发送/已接收字节总数和稳定状态。
func (e *Engine) Stats() (tx int64, rx int64, stable bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.txCount, e.rxCount, e.stable
}

// ActiveModeID 返回引擎当前活跃的工作模式 ID。
func (e *Engine) ActiveModeID() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.activeModeID
}

// Logs 返回当前日志快照的副本。
func (e *Engine) Logs() []LogEntry {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]LogEntry, len(e.logs))
	copy(out, e.logs)
	return out
}

// ClearLogs 清空日志和收发计数。
func (e *Engine) ClearLogs() {
	e.mu.Lock()
	e.logs = nil
	e.txCount = 0
	e.rxCount = 0
	e.mu.Unlock()
	e.notify()
}

// UpdateState 同步 UI 当前的预设、模式、变量、稳定与零漂状态到引擎。
func (e *Engine) UpdateState(p protocol.Preset, modeID string, vars map[string]float64, stable bool, autoStab bool, autoStabMs int, driftOn bool, driftVal float64) {
	e.mu.Lock()
	e.preset = p.Clone()
	e.activeModeID = modeID
	cp := make(map[string]float64, len(vars))
	for k, v := range vars {
		cp[k] = v
	}
	e.varValues = cp
	e.stable = stable
	e.autoStabEnable = autoStab
	e.autoStabMs = autoStabMs
	e.driftEnabled = driftOn
	e.driftValue = driftVal
	e.mu.Unlock()
}

// SetStable 直接修改稳定状态。
func (e *Engine) SetStable(stable bool) {
	e.mu.Lock()
	if e.stabTimer != nil {
		e.stabTimer.Stop()
		e.stabTimer = nil
	}
	e.stable = stable
	e.mu.Unlock()
	e.notify()
}

// BumpUnstable 在变量调整时暂时置为不稳定，并按配置延迟自动恢复稳定。
func (e *Engine) BumpUnstable(onStable func()) {
	e.mu.Lock()
	if !e.autoStabEnable || e.autoStabMs <= 0 {
		e.mu.Unlock()
		return
	}
	if e.stabTimer != nil {
		e.stabTimer.Stop()
	}
	e.stable = false
	delay := time.Duration(e.autoStabMs) * time.Millisecond
	e.stabTimer = time.AfterFunc(delay, func() {
		e.mu.Lock()
		e.stable = true
		e.stabTimer = nil
		e.mu.Unlock()
		if onStable != nil {
			onStable()
		}
		e.notify()
	})
	e.mu.Unlock()
}

// Start 打开指定串口并启动收发循环。
func (e *Engine) Start(portName string, cfg protocol.SerialConfig) error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("%s", i18n.Tf("serial.alreadyRunning", e.portName))
	}
	mode := toSerialMode(cfg)
	port, err := serial.Open(portName, mode)
	if err != nil {
		e.mu.Unlock()
		return fmt.Errorf(i18n.T("serial.openFailed"), portName, err)
	}
	_ = port.SetReadTimeout(100 * time.Millisecond)

	e.port = port
	e.portName = portName
	e.running = true
	e.stopCh = make(chan struct{})
	stopCh := e.stopCh
	e.addLogLocked("SYS", nil, i18n.Tf("serial.logOpened", portName, cfg.BaudRate, cfg.DataBits, strings.ToUpper(cfg.Parity), cfg.StopBits))
	e.mu.Unlock()

	go e.txLoop(stopCh)
	go e.rxLoop(stopCh, port)
	e.notify()
	return nil
}

// Stop 关闭当前串口会话。
func (e *Engine) Stop() {
	e.mu.Lock()
	if !e.running {
		e.mu.Unlock()
		return
	}
	port := e.port
	name := e.portName
	stopCh := e.stopCh
	if e.stabTimer != nil {
		e.stabTimer.Stop()
		e.stabTimer = nil
	}
	e.running = false
	e.port = nil
	e.portName = ""
	close(stopCh)
	if port != nil {
		_ = port.Close()
	}
	e.addLogLocked("SYS", nil, i18n.Tf("serial.logClosed", name))
	e.mu.Unlock()
	e.notify()
}

// SendOnce 立即发送一帧当前工作模式的数据（用于手动单发测试）。
func (e *Engine) SendOnce() error {
	e.mu.Lock()
	if !e.running || e.port == nil {
		e.mu.Unlock()
		return fmt.Errorf("%s", i18n.T("serial.notOpen"))
	}
	frame, warns, modeName := e.buildCurrentFrameLocked()
	port := e.port
	e.mu.Unlock()

	if len(frame) == 0 {
		return fmt.Errorf("%s", i18n.Tf("serial.emptyModeOutput", modeName))
	}
	if err := e.writeFrame(port, frame, i18n.T("serial.manualSend")); err != nil {
		return err
	}
	for _, w := range warns {
		e.logSys("WARN: " + w)
	}
	return nil
}

// SendRaw 立即发送指定原始字节。
func (e *Engine) SendRaw(data []byte, note string) error {
	e.mu.Lock()
	if !e.running || e.port == nil {
		e.mu.Unlock()
		return fmt.Errorf("%s", i18n.T("serial.notOpen"))
	}
	port := e.port
	e.mu.Unlock()
	if len(data) == 0 {
		return fmt.Errorf("%s", i18n.T("serial.emptyPayload"))
	}
	return e.writeFrame(port, data, note)
}

func (e *Engine) txLoop(stopCh <-chan struct{}) {
	for {
		e.mu.Lock()
		if !e.running || e.port == nil {
			e.mu.Unlock()
			return
		}
		mode := e.preset.ModeByID(e.activeModeID)
		kind := protocol.ModeOff
		interval := 500 * time.Millisecond
		stable := e.stable
		var frame []byte
		if mode != nil {
			kind = mode.Kind
			if mode.IntervalMs >= 20 {
				interval = time.Duration(mode.IntervalMs) * time.Millisecond
			}
		}
		shouldSend := kind == protocol.ModeInterval || (kind == protocol.ModeStable && stable)
		if shouldSend {
			frame, _, _ = e.buildCurrentFrameLocked()
		}
		port := e.port
		e.mu.Unlock()

		if shouldSend && len(frame) > 0 {
			_ = e.writeFrame(port, frame, "")
		}

		wait := interval
		if !shouldSend {
			wait = 100 * time.Millisecond
		}
		select {
		case <-stopCh:
			return
		case <-time.After(wait):
		}
	}
}

func (e *Engine) rxLoop(stopCh <-chan struct{}, port serial.Port) {
	buf := make([]byte, 256)
	var rxAccum []byte
	lastRx := time.Now()

	for {
		select {
		case <-stopCh:
			return
		default:
		}

		n, err := port.Read(buf)
		if err != nil {
			select {
			case <-stopCh:
				return
			default:
				e.logErr(i18n.Tf("serial.readErr", err.Error()))
				e.Stop()
				return
			}
		}
		if n == 0 {
			// 超时未收到新字节，若缓冲已有残留则清理避免死锁
			if len(rxAccum) > 0 && time.Since(lastRx) > 600*time.Millisecond {
				rxAccum = nil
			}
			continue
		}
		lastRx = time.Now()
		chunk := make([]byte, n)
		copy(chunk, buf[:n])

		e.mu.Lock()
		e.rxCount += int64(n)
		e.addLogLocked("RX", chunk, "")
		rxAccum = append(rxAccum, chunk...)
		if len(rxAccum) > 512 {
			rxAccum = rxAccum[len(rxAccum)-512:]
		}
		mode := e.preset.ModeByID(e.activeModeID)
		isPoll := mode != nil && mode.Kind == protocol.ModePoll
		match := protocol.MatchRule(e.preset.Rules, rxAccum, isPoll)
		var reply []byte
		var ruleName string
		var warns []string
		if match != nil {
			if match.Rule.SwitchModeID != "" {
				if target := e.preset.ModeByID(match.Rule.SwitchModeID); target != nil && target.ID != e.activeModeID {
					e.activeModeID = target.ID
					mode = target
					e.addLogLocked("SYS", nil, i18n.Tf("serial.logModeSwitched", match.Rule.Name, target.Name))
				}
			}
			drift := 0.0
			if e.driftEnabled {
				drift = e.driftValue
			}
			vals, ew := protocol.EvalVariables(e.preset.Variables, e.varValues, drift)
			warns = append(warns, ew...)
			var rw []string
			reply, rw = protocol.BuildRuleReplyWithState(match.Rule, &e.preset, mode, vals, e.stable)
			warns = append(warns, rw...)
			ruleName = match.Rule.Name
			if match.Consumed >= len(rxAccum) {
				rxAccum = nil
			} else {
				rxAccum = append([]byte(nil), rxAccum[match.Consumed:]...)
			}
		}
		e.mu.Unlock()

		e.notify()

		if len(reply) > 0 {
			note := i18n.T("serial.reply")
			if ruleName != "" {
				note = i18n.Tf("serial.replyNamed", ruleName)
			}
			_ = e.writeFrame(port, reply, note)
		}
		for _, w := range warns {
			e.logSys("WARN: " + w)
		}
	}
}

func (e *Engine) buildCurrentFrameLocked() ([]byte, []string, string) {
	mode := e.preset.ModeByID(e.activeModeID)
	if mode == nil {
		return nil, nil, ""
	}
	drift := 0.0
	if e.driftEnabled {
		drift = e.driftValue
	}
	vals, ew := protocol.EvalVariables(e.preset.Variables, e.varValues, drift)
	frame, fw := protocol.BuildFrameWithState(mode.Segments, vals, e.stable)
	return frame, append(ew, fw...), mode.Name
}

func (e *Engine) writeFrame(port serial.Port, data []byte, note string) error {
	n, err := port.Write(data)
	if err != nil {
		e.logErr(i18n.Tf("serial.sendErr", err.Error()))
		return err
	}
	e.mu.Lock()
	e.txCount += int64(n)
	cp := make([]byte, len(data))
	copy(cp, data)
	e.addLogLocked("TX", cp, note)
	e.mu.Unlock()
	e.notify()
	return nil
}

func (e *Engine) logSys(text string) {
	e.mu.Lock()
	e.addLogLocked("SYS", nil, text)
	e.mu.Unlock()
	e.notify()
}

func (e *Engine) logErr(text string) {
	e.mu.Lock()
	e.addLogLocked("ERR", nil, text)
	e.mu.Unlock()
	e.notify()
}

func (e *Engine) addLogLocked(dir string, raw []byte, text string) {
	entry := LogEntry{
		Time: time.Now(),
		Dir:  dir,
		Raw:  raw,
		Text: text,
	}
	e.logs = append(e.logs, entry)
	if len(e.logs) > e.maxLogs {
		e.logs = e.logs[len(e.logs)-e.maxLogs:]
	}
}

func toSerialMode(cfg protocol.SerialConfig) *serial.Mode {
	baud := cfg.BaudRate
	if baud <= 0 {
		baud = 9600
	}
	dataBits := cfg.DataBits
	if dataBits < 5 || dataBits > 8 {
		dataBits = 8
	}
	parity := serial.NoParity
	switch strings.ToLower(cfg.Parity) {
	case "odd":
		parity = serial.OddParity
	case "even":
		parity = serial.EvenParity
	case "mark":
		parity = serial.MarkParity
	case "space":
		parity = serial.SpaceParity
	}
	stopBits := serial.OneStopBit
	if cfg.StopBits == 2 {
		stopBits = serial.TwoStopBits
	}
	return &serial.Mode{
		BaudRate: baud,
		DataBits: dataBits,
		Parity:   parity,
		StopBits: stopBits,
	}
}
