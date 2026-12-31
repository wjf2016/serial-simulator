package protocol

import "bytes"

// MatchResult 描述一次应答规则匹配的结果。
type MatchResult struct {
	Rule     *ResponseRule
	Consumed int // 已消费的接收缓冲区字节数
}

// MatchRule 在接收缓冲区中查找第一条命中的启用规则。
// 若 onlyPoll 为 false，会跳过标记为 OnlyPollMode 的规则。
func MatchRule(rules []ResponseRule, rx []byte, isPollMode bool) *MatchResult {
	if len(rx) == 0 {
		return nil
	}
	for i := range rules {
		r := &rules[i]
		if !r.Enabled {
			continue
		}
		if r.OnlyPollMode && !isPollMode {
			continue
		}
		pat, err := DecodeBytes(r.Encoding, r.Pattern)
		if err != nil || len(pat) == 0 {
			continue
		}
		switch r.MatchKind {
		case MatchPrefix:
			if bytes.HasPrefix(rx, pat) {
				consumed := len(rx)
				if !r.IgnoreCRLF {
					consumed = len(pat)
				}
				return &MatchResult{Rule: r, Consumed: consumed}
			}
		default: // exact
			candidate := rx
			if r.IgnoreCRLF {
				candidate = bytes.TrimRight(rx, "\r\n")
			}
			if bytes.Equal(candidate, pat) {
				return &MatchResult{Rule: r, Consumed: len(rx)}
			}
		}
	}
	return nil
}

// BuildRuleReply 根据命中规则与当前设备状态生成应答字节（默认稳定状态为 true）。
func BuildRuleReply(rule *ResponseRule, preset *Preset, activeMode *WorkMode, vals map[string]float64) ([]byte, []string) {
	return BuildRuleReplyWithState(rule, preset, activeMode, vals, true)
}

// BuildRuleReplyWithState 根据命中规则、当前设备状态及稳定状态生成应答字节。
func BuildRuleReplyWithState(rule *ResponseRule, preset *Preset, activeMode *WorkMode, vals map[string]float64, stable bool) ([]byte, []string) {
	if rule == nil {
		return nil, nil
	}
	switch rule.ReplyKind {
	case ReplyNone:
		return nil, nil
	case ReplyFixed:
		data, err := DecodeBytes(rule.ReplyEnc, rule.ReplyValue)
		if err != nil {
			return nil, []string{err.Error()}
		}
		return data, nil
	case ReplyModeID:
		m := preset.ModeByID(rule.ReplyModeID)
		if m == nil {
			return nil, []string{"未找到应答引用的工作模式"}
		}
		return BuildFrameWithState(m.Segments, vals, stable)
	default: // active_mode
		if activeMode == nil {
			return nil, []string{"当前无活跃工作模式"}
		}
		return BuildFrameWithState(activeMode.Segments, vals, stable)
	}
}
