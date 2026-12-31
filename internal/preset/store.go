package preset

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"serial-simulator/internal/protocol"
)

const appDirName = "serial-simulator"

var unsafeFileChars = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// AppDataDir 返回 %AppData%\serial-simulator 目录路径。
func AppDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appDirName), nil
}

// PresetsDir 返回 %AppData%\serial-simulator\presets 目录路径。
func PresetsDir() (string, error) {
	base, err := AppDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "presets"), nil
}

// Store 负责设备预设 JSON 文件的加载、保存、导入导出和恢复默认。
type Store struct {
	Dir string
}

// NewDefaultStore 使用 %AppData%\serial-simulator\presets 创建存储实例。
func NewDefaultStore() (*Store, error) {
	dir, err := PresetsDir()
	if err != nil {
		return nil, err
	}
	return &Store{Dir: dir}, nil
}

// Ensure 初始化目录；自动补释放尚未存在的内置预设文件（不覆盖用户已有文件）。
func (s *Store) Ensure() error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	for _, p := range BuiltinPresets() {
		target := filepath.Join(s.Dir, sanitizeID(p.ID)+".json")
		if _, err := os.Stat(target); os.IsNotExist(err) {
			if err := s.Save(p); err != nil {
				return err
			}
		}
	}
	return nil
}

// LoadAll 读取目录下所有有效的预设 JSON，内置大华预设排在首位。
func (s *Store) LoadAll() ([]protocol.Preset, error) {
	if err := s.Ensure(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}
	var list []protocol.Preset
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".json") {
			continue
		}
		path := filepath.Join(s.Dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var p protocol.Preset
		if err := json.Unmarshal(data, &p); err != nil {
			continue
		}
		if strings.TrimSpace(p.ID) == "" {
			p.ID = strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		}
		if strings.TrimSpace(p.Name) == "" {
			p.Name = p.ID
		}
		normalizePreset(&p)
		list = append(list, p)
	}
	if len(list) == 0 {
		list = BuiltinPresets()
	}
	sort.SliceStable(list, func(i, j int) bool {
		order := func(p protocol.Preset) int {
			switch p.ID {
			case DahuaPresetID:
				return 0
			case YintuoPresetID:
				return 1
			case GenericPresetID:
				return 2
			default:
				if p.Builtin {
					return 3
				}
				return 4
			}
		}
		oi, oj := order(list[i]), order(list[j])
		if oi != oj {
			return oi < oj
		}
		return list[i].Name < list[j].Name
	})
	return list, nil
}

// Save 保存单个预设到 <Dir>/<id>.json。
func (s *Store) Save(p protocol.Preset) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	if strings.TrimSpace(p.ID) == "" {
		p.ID = GenerateID(p.Name)
	}
	normalizePreset(&p)
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(s.Dir, sanitizeID(p.ID)+".json")
	return os.WriteFile(target, data, 0o644)
}

// Delete 删除指定预设文件。
func (s *Store) Delete(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("预设 ID 不能为空")
	}
	target := filepath.Join(s.Dir, sanitizeID(id)+".json")
	err := os.Remove(target)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// RestoreBuiltins 强制重置写入内置预设，不影响用户自定义预设。
func (s *Store) RestoreBuiltins() error {
	for _, p := range BuiltinPresets() {
		if err := s.Save(p); err != nil {
			return err
		}
	}
	return nil
}

// ImportFile 从指定路径导入预设 JSON 并保存。
func (s *Store) ImportFile(path string) (protocol.Preset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return protocol.Preset{}, err
	}
	var p protocol.Preset
	if err := json.Unmarshal(data, &p); err != nil {
		return protocol.Preset{}, fmt.Errorf("JSON 解析失败：%w", err)
	}
	if strings.TrimSpace(p.Name) == "" {
		return protocol.Preset{}, errors.New("预设缺少 name 字段")
	}
	p.Builtin = false
	if strings.TrimSpace(p.ID) == "" || p.ID == DahuaPresetID || p.ID == YintuoPresetID || p.ID == GenericPresetID {
		p.ID = GenerateID(p.Name)
	}
	normalizePreset(&p)
	if err := s.Save(p); err != nil {
		return protocol.Preset{}, err
	}
	return p, nil
}

// ExportFile 将预设写入指定路径。
func (s *Store) ExportFile(path string, p protocol.Preset) error {
	normalizePreset(&p)
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// OpenDir 在资源管理器中打开预设目录。
func (s *Store) OpenDir() error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	return exec.Command("explorer.exe", s.Dir).Start()
}

// GenerateID 生成唯一安全预设 ID。
func GenerateID(name string) string {
	slug := sanitizeID(strings.ToLower(strings.TrimSpace(name)))
	if slug == "" {
		slug = "preset"
	}
	return fmt.Sprintf("%s-%d", slug, time.Now().Unix()%100000)
}

func sanitizeID(id string) string {
	cleaned := unsafeFileChars.ReplaceAllString(id, "-")
	cleaned = strings.Trim(cleaned, "-")
	if cleaned == "" {
		return "preset"
	}
	return cleaned
}

func normalizePreset(p *protocol.Preset) {
	if p.Serial.BaudRate <= 0 {
		p.Serial.BaudRate = 9600
	}
	if p.Serial.DataBits < 5 || p.Serial.DataBits > 8 {
		p.Serial.DataBits = 8
	}
	if p.Serial.Parity == "" {
		p.Serial.Parity = "none"
	}
	if p.Serial.StopBits != 1 && p.Serial.StopBits != 2 {
		p.Serial.StopBits = 1
	}
	if p.Variables == nil {
		p.Variables = []protocol.Variable{}
	}
	if p.Modes == nil {
		p.Modes = []protocol.WorkMode{}
	}
	if p.Rules == nil {
		p.Rules = []protocol.ResponseRule{}
	}
	for i := range p.Modes {
		if p.Modes[i].Segments == nil {
			p.Modes[i].Segments = []protocol.Segment{}
		}
		if p.Modes[i].Kind == "" {
			p.Modes[i].Kind = protocol.ModeInterval
		}
		if p.Modes[i].IntervalMs <= 0 && (p.Modes[i].Kind == protocol.ModeInterval || p.Modes[i].Kind == protocol.ModeStable) {
			p.Modes[i].IntervalMs = 500
		}
	}
}
