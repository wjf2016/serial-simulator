// Package i18n 提供简体中文与英语的双语本地化及系统语言检测能力。
// 当系统语言既不是简体中文也不是英语时，默认回退为英语。
package i18n

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
)

// 语言偏好常量。
const (
	LangAuto = ""      // 跟随系统语言（未匹配时回退英语）
	LangZhCN = "zh-CN" // 简体中文
	LangEn   = "en"    // 英语
)

var activeLang atomic.Value

func init() {
	activeLang.Store(LangEn)
}

// NormalizePreference 规范化用户保存的语言偏好；非法值返回 LangAuto。
func NormalizePreference(raw string) string {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(raw, "_", "-"))) {
	case LangAuto, "auto", "system":
		return LangAuto
	case "zh", "zh-cn", "zh-sg", "zh-hans":
		return LangZhCN
	case "en", "en-us", "en-gb":
		return LangEn
	default:
		return LangAuto
	}
}

// MatchLanguage 从候选语言列表中选择受支持的语言。
// 仅简体中文（zh / zh-CN / zh-SG / zh-Hans*）与英语（en / en-*）视为命中；
// 繁体中文或其余语言继续向后匹配，全部未命中时返回 LangEn。
func MatchLanguage(candidates []string) string {
	for _, raw := range candidates {
		tag := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(raw, "_", "-")))
		if tag == "" {
			continue
		}
		// 去掉 locale 编码后缀（如 zh_CN.UTF-8）与修饰符（@euro）
		if idx := strings.IndexAny(tag, ".@"); idx >= 0 {
			tag = tag[:idx]
		}
		if tag == "zh" || tag == "zh-cn" || tag == "zh-sg" || tag == "zh-hans" ||
			strings.HasPrefix(tag, "zh-hans-") || strings.HasPrefix(tag, "zh-cn-") || strings.HasPrefix(tag, "zh-sg-") {
			return LangZhCN
		}
		if tag == "en" || strings.HasPrefix(tag, "en-") {
			return LangEn
		}
	}
	return LangEn
}

func envLocaleCandidates() []string {
	var out []string
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// Resolve 根据用户偏好计算实际生效的语言代码（LangZhCN 或 LangEn）。
func Resolve(pref string) string {
	switch NormalizePreference(pref) {
	case LangZhCN:
		return LangZhCN
	case LangEn:
		return LangEn
	default:
		return DetectSystemLanguage()
	}
}

// SetPreference 设置用户语言偏好并返回实际生效的语言代码。
func SetPreference(pref string) string {
	lang := Resolve(pref)
	activeLang.Store(lang)
	return lang
}

// Current 返回当前生效的语言代码（LangZhCN 或 LangEn）。
func Current() string {
	if v, ok := activeLang.Load().(string); ok && (v == LangZhCN || v == LangEn) {
		return v
	}
	return LangEn
}

// IsChinese 返回当前是否为简体中文。
func IsChinese() bool {
	return Current() == LangZhCN
}

// T 返回当前语言下 key 对应的文本；缺失时回退英文，仍缺失时返回 key。
func T(key string) string {
	lang := Current()
	if m, ok := messages[lang]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	if m, ok := messages[LangEn]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	return key
}

// Tf 返回当前语言下格式化后的文本。
func Tf(key string, args ...any) string {
	return fmt.Sprintf(T(key), args...)
}
