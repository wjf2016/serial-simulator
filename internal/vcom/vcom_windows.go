//go:build windows

// Package vcom 管理内置 com0com 虚拟串口驱动的安装、卸载、诊断与串口对增删。
package vcom

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/sys/windows"
	"golang.org/x/text/encoding/simplifiedchinese"

	"serial-simulator/internal/i18n"
)

//go:embed embedded/Setup_com0com_v3.0.0.0_W7_x64_signed.exe
var embeddedInstaller []byte

// InstallerFileName 为内置 x64 签名安装包文件名。
const InstallerFileName = "Setup_com0com_v3.0.0.0_W7_x64_signed.exe"

// Pair 描述一对已创建的 com0com 虚拟串口。
type Pair struct {
	Index    int
	PortA    string
	PortB    string
	Standard bool // 是否已注册到 Windows 标准 Ports (COM & LPT) 设备类
}

// DeviceDiag 描述设备管理器中检测到的 com0com 设备诊断信息。
type DeviceDiag struct {
	Name      string
	Status    string
	PNPClass  string
	ErrorCode int
}

// Status 汇总虚拟串口驱动环境状态。
type Status struct {
	Installed           bool
	SetupCPath          string
	UninstPath          string
	HasError52          bool
	HasNonStandardClass bool
	TestSigning         bool
	Devices             []DeviceDiag
	Pairs               []Pair
	DiagError           string
}

// IsAdmin 返回当前进程是否具有管理员权限。
func IsAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

// RelaunchAdmin 以管理员身份重新启动当前程序。
func RelaunchAdmin(hwnd uintptr) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	return windows.ShellExecute(windows.Handle(hwnd), verb, file, nil, nil, windows.SW_SHOWNORMAL)
}

func requireAdmin() error {
	if !IsAdmin() {
		return errors.New(i18n.T("vcom.errRequireAdmin"))
	}
	return nil
}

// ExtractInstaller 将内嵌的 com0com 安装包释放到 %AppData%\serial-simulator\drivers\com0com\。
func ExtractInstaller() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "serial-simulator", "drivers", "com0com")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	target := filepath.Join(dir, InstallerFileName)
	if info, err := os.Stat(target); err == nil && info.Size() == int64(len(embeddedInstaller)) {
		return target, nil
	}
	if err := os.WriteFile(target, embeddedInstaller, 0o644); err != nil {
		return "", err
	}
	return target, nil
}

// EmbeddedSize 返回内嵌安装包的字节大小。
func EmbeddedSize() int {
	return len(embeddedInstaller)
}

// FindSetupC 查找系统中已安装的 com0com setupc.exe 路径。
func FindSetupC() string {
	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "com0com", "setupc.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "com0com", "setupc.exe"),
	}
	for _, p := range candidates {
		if p == "" {
			continue
		}
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

// QueryStatus 检查驱动安装状态、Error 52 签名阻止及已有虚拟串口对。
func QueryStatus() Status {
	var st Status
	setupc := FindSetupC()
	if setupc != "" {
		st.Installed = true
		st.SetupCPath = setupc
		uninst := filepath.Join(filepath.Dir(setupc), "uninstall.exe")
		if _, err := os.Stat(uninst); err == nil {
			st.UninstPath = uninst
		}
		if pairs, err := ListPairs(setupc); err == nil {
			st.Pairs = pairs
		} else {
			st.DiagError = err.Error()
		}
	}

	if devs, err := queryCom0ComDevices(); err == nil {
		st.Devices = devs
		for _, d := range devs {
			if d.ErrorCode == 52 || d.ErrorCode == 577 {
				st.HasError52 = true
			}
			if strings.Contains(strings.ToLower(d.Name), "serial port emulator cnc") &&
				!strings.EqualFold(strings.TrimSpace(d.PNPClass), "Ports") {
				st.HasNonStandardClass = true
			}
		}
		if len(st.Pairs) == 0 && len(devs) > 0 {
			st.Pairs = ParsePairsFromDevices(devs)
		}
		for i := range st.Pairs {
			if isPairInPortsClass(devs, st.Pairs[i].Index) {
				st.Pairs[i].Standard = true
			}
		}
	}
	st.TestSigning = queryTestSigning()
	return st
}

// Install 使用内嵌安装包静默安装 com0com（跳过默认 CNCA0/CNCB0 对，由界面按需创建）。
func Install(customInstallerPath string) error {
	if err := requireAdmin(); err != nil {
		return err
	}
	installer := strings.TrimSpace(customInstallerPath)
	if installer == "" {
		var err error
		installer, err = ExtractInstaller()
		if err != nil {
			return fmt.Errorf(i18n.T("vcom.errExtractFail"), err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, installer, "/S")
	cmd.Dir = filepath.Dir(installer)
	cmd.Env = append(os.Environ(),
		"CNC_INSTALL_START_MENU_SHORTCUTS=NO",
		"CNC_INSTALL_CNCA0_CNCB0_PORTS=NO",
		"CNC_INSTALL_COMX_COMX_PORTS=NO",
	)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return errors.New(i18n.T("vcom.errInstallTimeout"))
	}
	if err != nil {
		return fmt.Errorf(i18n.T("vcom.errInstallFail"), err, decodeOutput(out))
	}
	return nil
}

// Uninstall 调用 com0com 卸载程序。
func Uninstall() error {
	if err := requireAdmin(); err != nil {
		return err
	}
	setupc := FindSetupC()
	if setupc == "" {
		return errors.New(i18n.T("vcom.errNotInstalled"))
	}
	uninst := filepath.Join(filepath.Dir(setupc), "uninstall.exe")
	if _, err := os.Stat(uninst); err != nil {
		return fmt.Errorf("%s", i18n.Tf("vcom.errUninstNotFound", uninst))
	}
	cmd := exec.Command(uninst, "/S")
	cmd.Dir = filepath.Dir(uninst)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf(i18n.T("vcom.errUninstallFail"), err)
	}
	return nil
}

// ListPairs 调用 setupc.exe list 获取当前所有虚拟串口对。
func ListPairs(setupc string) ([]Pair, error) {
	if setupc == "" {
		setupc = FindSetupC()
	}
	if setupc == "" {
		return nil, errors.New(i18n.T("vcom.errNoCom0com"))
	}
	out, err := runHidden(filepath.Dir(setupc), setupc, "list")
	if err != nil {
		return nil, err
	}
	return ParseSetupCList(decodeOutput(out)), nil
}

var reSetupCLine = regexp.MustCompile(`(?i)^\s*CNC([AB])(\d+)\s+(.*)$`)
var reRealPortName = regexp.MustCompile(`(?i)RealPortName=([^\s,]+)`)
var rePortName = regexp.MustCompile(`(?i)(?:^|,|\s)PortName=([^\s,]+)`)
var reBusDevice = regexp.MustCompile(`(?i)bus for serial port pair emulator\s+(\d+)\s*\(([^<\s]+)\s*<->\s*([^)\s]+)\)`)

// ParsePairsFromDevices 在普通权限下 setupc.exe list 输出为空时，从设备管理器 PnP 名称解析串口对。
func ParsePairsFromDevices(devs []DeviceDiag) []Pair {
	var out []Pair
	seen := map[int]bool{}
	for _, d := range devs {
		m := reBusDevice.FindStringSubmatch(d.Name)
		if m == nil {
			continue
		}
		idx, err := strconv.Atoi(m[1])
		if err != nil || seen[idx] {
			continue
		}
		seen[idx] = true
		out = append(out, Pair{
			Index: idx,
			PortA: strings.ToUpper(strings.TrimSpace(m[2])),
			PortB: strings.ToUpper(strings.TrimSpace(m[3])),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out
}

// ParseSetupCList 解析 `setupc.exe list` 的文本输出。
// 优先读取 RealPortName（Ports 标准设备类真实端口号），其次回退 PortName。
func ParseSetupCList(output string) []Pair {
	byIndex := map[int]*Pair{}
	stdA := map[int]bool{}
	stdB := map[int]bool{}
	for _, line := range strings.Split(output, "\n") {
		m := reSetupCLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		side := strings.ToUpper(m[1])
		idx, err := strconv.Atoi(m[2])
		if err != nil {
			continue
		}
		rest := m[3]
		name := "CNC" + side + m[2]
		isStd := false
		if rm := reRealPortName.FindStringSubmatch(rest); rm != nil && rm[1] != "-" && rm[1] != "" {
			name = strings.ToUpper(rm[1])
			isStd = true
		} else if pm := rePortName.FindStringSubmatch(rest); pm != nil && pm[1] != "-" && pm[1] != "" {
			if strings.EqualFold(pm[1], "COM#") {
				isStd = true
			} else {
				name = strings.ToUpper(pm[1])
			}
		}
		pair := byIndex[idx]
		if pair == nil {
			pair = &Pair{Index: idx}
			byIndex[idx] = pair
		}
		if side == "A" {
			pair.PortA = name
			stdA[idx] = isStd
		} else {
			pair.PortB = name
			stdB[idx] = isStd
		}
	}
	var out []Pair
	for _, p := range byIndex {
		p.Standard = stdA[p.Index] && stdB[p.Index]
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out
}

func isPairInPortsClass(devs []DeviceDiag, index int) bool {
	tagA := fmt.Sprintf("CNCA%d", index)
	tagB := fmt.Sprintf("CNCB%d", index)
	foundA, foundB := false, false
	okA, okB := false, false
	for _, d := range devs {
		upper := strings.ToUpper(d.Name)
		if strings.Contains(upper, tagA) {
			foundA = true
			okA = strings.EqualFold(strings.TrimSpace(d.PNPClass), "Ports")
		}
		if strings.Contains(upper, tagB) {
			foundB = true
			okB = strings.EqualFold(strings.TrimSpace(d.PNPClass), "Ports")
		}
	}
	return foundA && foundB && okA && okB
}

// CreatePair 创建一对注册到标准 Windows "端口 (COM 和 LPT)" 设备类的虚拟串口（如 COM10 和 COM11）。
// 使用 PortName=COM# 调用 Ports 类安装器，确保 Electron serialport 9.x 等软件也能枚举到。
func CreatePair(portA, portB string) error {
	if err := requireAdmin(); err != nil {
		return err
	}
	portA = strings.ToUpper(strings.TrimSpace(portA))
	portB = strings.ToUpper(strings.TrimSpace(portB))
	if portA == "" || portB == "" || portA == portB {
		return errors.New(i18n.T("vcom.errDistinctPorts"))
	}
	setupc := FindSetupC()
	if setupc == "" {
		return errors.New(i18n.T("vcom.errInstallFirst"))
	}
	before, _ := ListPairs(setupc)
	existing := map[int]bool{}
	for _, p := range before {
		existing[p.Index] = true
	}

	dir := filepath.Dir(setupc)
	out, err := runHidden(dir, setupc, "install", "PortName=COM#,RealPortName="+portA, "PortName=COM#,RealPortName="+portB)
	if err != nil {
		return fmt.Errorf(i18n.T("vcom.errCreatePairFail"), err, decodeOutput(out))
	}

	after, lerr := ListPairs(setupc)
	if lerr == nil {
		for _, p := range after {
			if existing[p.Index] {
				continue
			}
			if p.PortA != portA {
				_, _ = runHidden(dir, setupc, "change", fmt.Sprintf("CNCA%d", p.Index), "RealPortName="+portA)
			}
			if p.PortB != portB {
				_, _ = runHidden(dir, setupc, "change", fmt.Sprintf("CNCB%d", p.Index), "RealPortName="+portB)
			}
			break
		}
	}
	return nil
}

// ConvertPairToStandard 将已创建的非标准 CNCPorts 虚拟串口对转换为标准 Ports (COM & LPT) 设备类，保留原端口号。
func ConvertPairToStandard(pair Pair) error {
	if err := requireAdmin(); err != nil {
		return err
	}
	setupc := FindSetupC()
	if setupc == "" {
		return errors.New(i18n.T("vcom.errNoCom0com"))
	}
	dir := filepath.Dir(setupc)
	cnca := fmt.Sprintf("CNCA%d", pair.Index)
	cncb := fmt.Sprintf("CNCB%d", pair.Index)
	if out, err := runHidden(dir, setupc, "change", cnca, "PortName=COM#,RealPortName="+pair.PortA); err != nil {
		return fmt.Errorf(i18n.T("vcom.errConvertPortFail"), cnca, err, decodeOutput(out))
	}
	if out, err := runHidden(dir, setupc, "change", cncb, "PortName=COM#,RealPortName="+pair.PortB); err != nil {
		return fmt.Errorf(i18n.T("vcom.errConvertPortFail"), cncb, err, decodeOutput(out))
	}
	return nil
}

// RemovePair 删除指定编号的虚拟串口对。
func RemovePair(index int) error {
	if err := requireAdmin(); err != nil {
		return err
	}
	setupc := FindSetupC()
	if setupc == "" {
		return errors.New(i18n.T("vcom.errNoCom0com"))
	}
	out, err := runHidden(filepath.Dir(setupc), setupc, "remove", strconv.Itoa(index))
	if err != nil {
		return fmt.Errorf(i18n.T("vcom.errRemovePairFail"), index, err, decodeOutput(out))
	}
	return nil
}

// SuggestFreePair 根据已有端口列表推荐两个未占用的 COM 端口号（优先 COM10/COM11 起）。
func SuggestFreePair(used []string) (string, string) {
	taken := map[string]bool{}
	for _, u := range used {
		taken[strings.ToUpper(strings.TrimSpace(u))] = true
	}
	var free []string
	for i := 10; i <= 99 && len(free) < 2; i++ {
		name := fmt.Sprintf("COM%d", i)
		if !taken[name] {
			free = append(free, name)
		}
	}
	if len(free) < 2 {
		return "COM10", "COM11"
	}
	return free[0], free[1]
}

// OpenDriversDir 打开驱动释放目录。
func OpenDriversDir() error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, "serial-simulator", "drivers", "com0com")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return exec.Command("explorer.exe", dir).Start()
}

func runHidden(dir, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return out, errors.New(i18n.T("vcom.errDriverTimeout"))
	}
	if err != nil {
		detail := strings.TrimSpace(decodeOutput(out))
		if detail == "" {
			return out, err
		}
		return out, fmt.Errorf("%v: %s", err, detail)
	}
	return out, nil
}

func queryCom0ComDevices() ([]DeviceDiag, error) {
	out, err := powershell(`
$devs = @(Get-CimInstance Win32_PnPEntity | Where-Object { $_.Name -match 'com0com|CNCA|CNCB' -or $_.Service -eq 'com0com' -or $_.DeviceID -match '^COM0COM|^ROOT\\COM0COM' })
$rows = @($devs | ForEach-Object {
  [pscustomobject]@{
    Name = [string]$_.Name
    Status = [string]$_.Status
    PNPClass = [string]$_.PNPClass
    ErrorCode = [int]$_.ConfigManagerErrorCode
  }
})
ConvertTo-Json -InputObject $rows -Compress
`)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(out))
	if text == "" || text == "null" {
		return nil, nil
	}
	var devs []DeviceDiag
	if err := json.Unmarshal([]byte(text), &devs); err != nil {
		return nil, err
	}
	return devs, nil
}

func queryTestSigning() bool {
	if !IsAdmin() {
		return false
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return false
	}
	out, err := runHidden(system, filepath.Join(system, "bcdedit.exe"), "/enum", "{current}")
	if err != nil {
		return false
	}
	lower := strings.ToLower(decodeOutput(out))
	return strings.Contains(lower, "testsigning") && strings.Contains(lower, "yes")
}

func powershell(body string) ([]byte, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	const setup = `$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
try {
`
	const handleError = `
} catch {
  [Console]::Error.WriteLine($_.Exception.Message)
  exit 1
}
`
	code := utf16.Encode([]rune(setup + body + handleError))
	data := make([]byte, 2*len(code))
	for i, unit := range code {
		binary.LittleEndian.PutUint16(data[2*i:], unit)
	}
	return runHidden(system, filepath.Join(system, `WindowsPowerShell\v1.0\powershell.exe`),
		"-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(data))
}

func decodeOutput(raw []byte) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	if utf8.Valid(raw) {
		return string(raw)
	}
	if dec, err := simplifiedchinese.GBK.NewDecoder().Bytes(raw); err == nil {
		return string(dec)
	}
	return string(raw)
}
