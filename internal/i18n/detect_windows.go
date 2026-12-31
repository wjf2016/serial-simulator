//go:build windows

package i18n

import "golang.org/x/sys/windows"

// DetectSystemLanguage 检测 Windows 系统首选 UI 语言，未命中时回退英语。
func DetectSystemLanguage() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err == nil && len(langs) > 0 {
		return MatchLanguage(langs)
	}
	return MatchLanguage(envLocaleCandidates())
}
