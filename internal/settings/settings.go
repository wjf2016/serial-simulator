// Package settings 管理应用偏好设置（如关闭窗口行为、界面语言）的持久化。
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"

	"serial-simulator/internal/i18n"
)

// 关闭窗口行为常量。
const (
	CloseAsk      = ""         // 首次未选择，关闭时弹窗询问
	CloseMinimize = "minimize" // 最小化到系统通知栏
	CloseQuit     = "quit"     // 直接退出程序
)

// Settings 存储应用级偏好设置。
type Settings struct {
	CloseAction string `json:"closeAction"`        // "" | "minimize" | "quit"
	Language    string `json:"language,omitempty"` // "" (system) | "zh-CN" | "en"
}

// Path 返回 %AppData%\serial-simulator\settings.json 路径。
func Path() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "serial-simulator", "settings.json"), nil
}

// Load 读取本地偏好设置；文件不存在或解析失败时返回默认值。
func Load() Settings {
	p, err := Path()
	if err != nil {
		return Settings{}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return Settings{}
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}
	}
	if s.CloseAction != CloseMinimize && s.CloseAction != CloseQuit {
		s.CloseAction = CloseAsk
	}
	s.Language = i18n.NormalizePreference(s.Language)
	return s
}

// Save 保存偏好设置到本地 JSON 文件。
func Save(s Settings) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
