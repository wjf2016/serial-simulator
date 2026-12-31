//go:build !windows

package i18n

// DetectSystemLanguage 从环境变量检测系统语言，未命中时回退英语。
func DetectSystemLanguage() string {
	return MatchLanguage(envLocaleCandidates())
}
