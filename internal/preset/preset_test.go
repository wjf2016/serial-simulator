package preset_test

import (
	"bytes"
	"path/filepath"
	"regexp"
	"testing"

	"serial-simulator/internal/preset"
	"serial-simulator/internal/protocol"
)

func getDahua(t *testing.T) protocol.Preset {
	t.Helper()
	for _, p := range preset.BuiltinPresets() {
		if p.ID == preset.DahuaPresetID {
			return p
		}
	}
	t.Fatal("builtin dahua preset not found")
	return protocol.Preset{}
}

func TestDahuaContinuousFramesMatchRealDeviceAndWebOperator(t *testing.T) {
	p := getDahua(t)
	mode := p.ModeByID("232-1")
	if mode == nil {
		t.Fatal("missing 232-1 mode")
	}

	reWeight := regexp.MustCompile(`^[ -]\d{4}$`)
	rePrice := regexp.MustCompile(`^\s*\d+$`)

	cases := []struct {
		name      string
		weight    float64
		unitPrice float64
		wantHex   string
		wantWarn  bool
	}{
		{
			name:      "实测 0.200kg 单价 2.00",
			weight:    0.200,
			unitPrice: 2.00,
			wantHex:   "20 30 32 30 30 20 20 20 20 32 30 30 20 20 20 20 20 20 34 30 0A 0D",
		},
		{
			name:      "实测空秤零漂 -0.020kg",
			weight:    -0.020,
			unitPrice: 0,
			wantHex:   "2D 30 30 32 30 20 20 20 20 20 20 30 20 20 20 20 20 20 20 30 0A 0D",
		},
		{
			name:      "文档交叉验证 1.020kg × 987.65 = 1007.40",
			weight:    1.020,
			unitPrice: 987.65,
			wantHex:   "20 31 30 32 30 20 20 39 38 37 36 35 20 20 31 30 30 37 34 30 0A 0D",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vals, ew := protocol.EvalVariables(p.Variables, map[string]float64{
				"weight":    tc.weight,
				"unitPrice": tc.unitPrice,
			}, 0)
			if len(ew) > 0 {
				t.Fatalf("unexpected eval warnings: %v", ew)
			}
			frame, warns := protocol.BuildFrame(mode.Segments, vals)
			if len(frame) != 22 {
				t.Fatalf("frame length = %d, want 22 (%q)", len(frame), protocol.FormatReadable(frame))
			}
			gotHex := protocol.FormatHex(frame)
			if gotHex != tc.wantHex {
				t.Fatalf("hex mismatch:\n got: %s\nwant: %s\ntxt: %q", gotHex, tc.wantHex, protocol.FormatReadable(frame))
			}
			if (len(warns) > 0) != tc.wantWarn {
				t.Fatalf("warnings = %v, wantWarn=%v", warns, tc.wantWarn)
			}
			// 校验 kp7_web_operator/src/services/electronicScale/adapters/dahuaAcs30ab.js 的解析规则
			if !bytes.HasSuffix(frame, []byte{0x0A, 0x0D}) {
				t.Fatal("missing 0A 0D trailer")
			}
			payload := frame[:20]
			if !reWeight.Match(payload[0:5]) {
				t.Fatalf("weight field %q fails kp7_web_operator regex", string(payload[0:5]))
			}
			if !rePrice.Match(payload[7:12]) {
				t.Fatalf("unitPrice field %q fails kp7_web_operator regex", string(payload[7:12]))
			}
			if !rePrice.Match(payload[14:20]) {
				t.Fatalf("totalPrice field %q fails kp7_web_operator regex", string(payload[14:20]))
			}
		})
	}
}

func TestDahuaStableAndPollFramesAndRules(t *testing.T) {
	p := getDahua(t)

	// 232-2 稳定发送：7 字节
	stableMode := p.ModeByID("232-2")
	vals, _ := protocol.EvalVariables(p.Variables, map[string]float64{"weight": 0.200}, 0)
	sf, sw := protocol.BuildFrame(stableMode.Segments, vals)
	if len(sw) > 0 || len(sf) != 7 {
		t.Fatalf("stable frame len=%d warns=%v", len(sf), sw)
	}
	if protocol.FormatHex(sf) != "20 30 32 30 30 0A 0D" {
		t.Fatalf("unexpected stable hex: %s", protocol.FormatHex(sf))
	}

	// 232-3 应答发送：11 字节
	pollMode := p.ModeByID("232-3")
	pf, pw := protocol.BuildFrame(pollMode.Segments, vals)
	if len(pw) > 0 || len(pf) != 11 {
		t.Fatalf("poll frame len=%d warns=%v", len(pf), pw)
	}
	if protocol.FormatHex(pf) != "02 20 20 30 2E 32 30 30 20 4B 47" {
		t.Fatalf("unexpected poll hex: %s", protocol.FormatHex(pf))
	}

	// 指令匹配测试：仅 P 与 P\r\n 在 poll 模式下响应
	if m := protocol.MatchRule(p.Rules, []byte("P"), true); m == nil {
		t.Fatal("expected P to match in poll mode")
	}
	if m := protocol.MatchRule(p.Rules, []byte("P\r\n"), true); m == nil {
		t.Fatal("expected P+CRLF to match in poll mode")
	}
	if m := protocol.MatchRule(p.Rules, []byte("P"), false); m != nil {
		t.Fatal("did not expect P to match outside poll mode")
	}
	for _, neg := range [][]byte{[]byte("p"), []byte("W"), []byte("W\r\n"), []byte("R"), []byte{0x05}, []byte("?")} {
		if m := protocol.MatchRule(p.Rules, neg, true); m != nil {
			t.Fatalf("did not expect %q to match", string(neg))
		}
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "presets")
	s := &preset.Store{Dir: dir}
	list, err := s.LoadAll()
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	if len(list) < 2 || list[0].ID != preset.DahuaPresetID {
		t.Fatalf("unexpected default presets: %+v", list)
	}
	custom := list[1].Clone()
	custom.ID = "my-custom"
	custom.Name = "自定义仪表"
	custom.Builtin = false
	if err := s.Save(custom); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	list2, err := s.LoadAll()
	if err != nil {
		t.Fatalf("second LoadAll failed: %v", err)
	}
	if len(list2) != len(list)+1 {
		t.Fatalf("got %d presets, want %d", len(list2), len(list)+1)
	}
}

func TestFormulaAndOverflowWarning(t *testing.T) {
	v, err := protocol.EvalFormula("max(0, round(weight * unitPrice, 2))", map[string]float64{
		"weight":    -0.02,
		"unitPrice": 12.5,
	})
	if err != nil || v != 0 {
		t.Fatalf("got %v, %v; want 0, nil", v, err)
	}

	p := getDahua(t)
	mode := p.ModeByID("232-1")
	vals, _ := protocol.EvalVariables(p.Variables, map[string]float64{
		"weight":    12.5,
		"unitPrice": 1,
	}, 0)
	_, warns := protocol.BuildFrame(mode.Segments, vals)
	if len(warns) == 0 {
		t.Fatal("expected overflow warning when weight=12.5 exceeds 4 digits")
	}
}

func TestYintuoQYA126FramesAndModeSwitchRules(t *testing.T) {
	var p protocol.Preset
	found := false
	for _, item := range preset.BuiltinPresets() {
		if item.ID == preset.YintuoPresetID {
			p = item
			found = true
			break
		}
	}
	if !found {
		t.Fatal("builtin yintuo preset not found")
	}

	reYintuo := regexp.MustCompile(`([SU])\s+(\d+\.\d+)(kg[ga][a-z]?)`)
	vals, ew := protocol.EvalVariables(p.Variables, map[string]float64{"weight": 0.240}, 0)
	if len(ew) > 0 {
		t.Fatalf("unexpected eval warnings: %v", ew)
	}

	// 净重稳定：S  00.240kga\r\n
	netMode := p.ModeByID("active-net")
	netFrame, nw := protocol.BuildFrameWithState(netMode.Segments, vals, true)
	if len(nw) > 0 || string(netFrame) != "S  00.240kga\r\n" {
		t.Fatalf("net stable frame = %q warns=%v, want %q", string(netFrame), nw, "S  00.240kga\r\n")
	}
	if m := reYintuo.FindStringSubmatch(string(netFrame)); len(m) != 4 || m[1] != "S" || m[2] != "00.240" || m[3] != "kga" {
		t.Fatalf("net stable frame failed regex: %+v", m)
	}

	// 毛重不稳定：U  00.240kgg\r\n
	grossMode := p.ModeByID("active-gross")
	grossFrame, gw := protocol.BuildFrameWithState(grossMode.Segments, vals, false)
	if len(gw) > 0 || string(grossFrame) != "U  00.240kgg\r\n" {
		t.Fatalf("gross unstable frame = %q warns=%v, want %q", string(grossFrame), gw, "U  00.240kgg\r\n")
	}
	if m := reYintuo.FindStringSubmatch(string(grossFrame)); len(m) != 4 || m[1] != "U" || m[2] != "00.240" || m[3] != "kgg" {
		t.Fatalf("gross unstable frame failed regex: %+v", m)
	}

	// 15kg 双量程测试：12.500 -> "S  12.500kga\r\n"
	vals12, _ := protocol.EvalVariables(p.Variables, map[string]float64{"weight": 12.5}, 0)
	f12, w12 := protocol.BuildFrameWithState(netMode.Segments, vals12, true)
	if len(w12) > 0 || string(f12) != "S  12.500kga\r\n" {
		t.Fatalf("12.5kg frame = %q warns=%v", string(f12), w12)
	}

	// 控制指令 <PB>\t\n 与 <AL>\t\n 模式切换
	pbMatch := protocol.MatchRule(p.Rules, []byte("<PB>\t\n"), false)
	if pbMatch == nil || pbMatch.Rule.SwitchModeID != "active-net" || pbMatch.Rule.ReplyKind != protocol.ReplyNone {
		t.Fatalf("unexpected <PB> match: %+v", pbMatch)
	}
	alMatch := protocol.MatchRule(p.Rules, []byte("<AL>\t\n"), false)
	if alMatch == nil || alMatch.Rule.SwitchModeID != "passive" || alMatch.Rule.ReplyKind != protocol.ReplyNone {
		t.Fatalf("unexpected <AL> match: %+v", alMatch)
	}
	// 无 TAB 不应命中
	if bad := protocol.MatchRule(p.Rules, []byte("<PB>\n"), false); bad != nil {
		t.Fatalf("did not expect <PB>\\n without TAB to match")
	}
}
