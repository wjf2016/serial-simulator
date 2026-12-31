package i18n

import "testing"

func TestMatchLanguage(t *testing.T) {
	cases := []struct {
		name       string
		candidates []string
		want       string
	}{
		{name: "empty defaults to en", candidates: nil, want: LangEn},
		{name: "zh-CN matches simplified", candidates: []string{"zh-CN"}, want: LangZhCN},
		{name: "zh_CN.UTF-8 matches simplified", candidates: []string{"zh_CN.UTF-8"}, want: LangZhCN},
		{name: "zh-SG matches simplified", candidates: []string{"zh-SG"}, want: LangZhCN},
		{name: "zh-Hans-CN matches simplified", candidates: []string{"zh-Hans-CN"}, want: LangZhCN},
		{name: "zh bare matches simplified", candidates: []string{"zh"}, want: LangZhCN},
		{name: "zh-TW falls back to en", candidates: []string{"zh-TW"}, want: LangEn},
		{name: "zh-HK falls back to en", candidates: []string{"zh-HK"}, want: LangEn},
		{name: "zh-Hant falls back to en", candidates: []string{"zh-Hant-TW"}, want: LangEn},
		{name: "en-US matches en", candidates: []string{"en-US"}, want: LangEn},
		{name: "ja-JP falls back to en", candidates: []string{"ja-JP"}, want: LangEn},
		{name: "fr then zh-CN picks zh-CN", candidates: []string{"fr-FR", "zh-CN"}, want: LangZhCN},
		{name: "en-GB then zh-CN picks en", candidates: []string{"en-GB", "zh-CN"}, want: LangEn},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := MatchLanguage(tc.candidates); got != tc.want {
				t.Fatalf("MatchLanguage(%v) = %q, want %q", tc.candidates, got, tc.want)
			}
		})
	}
}

func TestDictionaryParity(t *testing.T) {
	zh := messages[LangZhCN]
	en := messages[LangEn]
	if len(zh) == 0 || len(en) == 0 {
		t.Fatal("language dictionaries must not be empty")
	}
	for k := range zh {
		if _, ok := en[k]; !ok {
			t.Errorf("key %q exists in zh-CN but missing in en", k)
		}
	}
	for k := range en {
		if _, ok := zh[k]; !ok {
			t.Errorf("key %q exists in en but missing in zh-CN", k)
		}
	}
}

func TestSetPreferenceAndFallback(t *testing.T) {
	orig := Current()
	defer SetPreference(orig)

	if got := SetPreference(LangZhCN); got != LangZhCN {
		t.Fatalf("got %q, want %q", got, LangZhCN)
	}
	if T("app.title") != "串口设备模拟器" {
		t.Fatalf("unexpected zh title: %q", T("app.title"))
	}

	if got := SetPreference(LangEn); got != LangEn {
		t.Fatalf("got %q, want %q", got, LangEn)
	}
	if T("app.title") != "Serial Device Simulator" {
		t.Fatalf("unexpected en title: %q", T("app.title"))
	}
	if T("missing.key") != "missing.key" {
		t.Fatalf("expected missing key to return itself, got %q", T("missing.key"))
	}
}

func TestNormalizePreference(t *testing.T) {
	if NormalizePreference("zh_CN") != LangZhCN {
		t.Fatal("expected zh_CN to normalize to zh-CN")
	}
	if NormalizePreference("en-US") != LangEn {
		t.Fatal("expected en-US to normalize to en")
	}
	if NormalizePreference("fr-FR") != LangAuto {
		t.Fatal("expected unsupported preference to normalize to auto")
	}
}
