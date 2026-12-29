package i18n

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestParseAcceptLanguage(t *testing.T) {
	cases := []struct {
		header string
		want   string
	}{
		{"", "en"},
		{"zh-CN,en;q=0.8", "zh-CN"},
		{"zh-SG,en;q=0.8", "zh-CN"},
		{"zh-HK,zh-TW;q=0.9", "zh-TW"},
		{"en-US,en;q=0.9", "en"},
		{"ja,en;q=0.8", "ja"},
		{"pt-PT,pt;q=0.9", "pt-BR"},
		{"id-ID,en;q=0.8", "id"},
		{"in-ID,en;q=0.8", "id"},
	}
	for _, tc := range cases {
		if got := ParseAcceptLanguage(tc.header); got != tc.want {
			t.Fatalf("ParseAcceptLanguage(%q) = %q, want %q", tc.header, got, tc.want)
		}
	}
}

func TestT(t *testing.T) {
	for _, code := range SupportedLocales {
		s := T(code, "response.success")
		if s == "" || s == "response.success" {
			t.Fatalf("missing response.success translation for %q: %q", code, s)
		}
	}
}

func TestTranslateWrappedLocaleError(t *testing.T) {
	base := NewErrorf("svc.rag.vector_store_in_use", 3)
	wrapped := fmt.Errorf("delete failed: %w", base)
	gotEn := TranslateError("en", wrapped)
	if !strings.Contains(gotEn, "3") || gotEn == wrapped.Error() {
		t.Fatalf("expected English translated LocaleError, got %q", gotEn)
	}
	gotZh := TranslateError("zh-CN", wrapped)
	if !strings.Contains(gotZh, "3") || !strings.Contains(gotZh, "知识库") {
		t.Fatalf("expected zh-CN translated wrapped LocaleError, got %q", gotZh)
	}
}

func TestIsProviderAPIKeyError(t *testing.T) {
	silicon := errors.New(`openai embedding error: {"error":{"message":"当前 API-KEY 无效，请检查密钥是否正确配置或已过期"}}`)
	if !IsProviderAPIKeyError(silicon) {
		t.Fatal("expected Chinese SiliconFlow-style message to match")
	}
	if IsProviderAPIKeyError(errors.New("unrelated validation failed")) {
		t.Fatal("expected unrelated error not to match")
	}
	if !IsProviderAPIKeyError(errors.New(`openai embedding error: {"error":{"type":"authentication_error"}}`)) {
		t.Fatal("expected authentication_error in embedding response to match")
	}
}

var fmtVerbRe = regexp.MustCompile(`%[-+#0 ]*[0-9*]*(\.[0-9*]*)?[bcdefgopqstvxDEFGOPSX%]`)

func extractFmtVerbs(s string) []string {
	matches := fmtVerbRe.FindAllString(s, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if m == "%%" {
			continue
		}
		out = append(out, m)
	}
	sort.Strings(out)
	return out
}

func TestLocaleJSONKeyParityWithEnglish(t *testing.T) {
	if err := ensureBundle(); err != nil {
		t.Fatal(err)
	}
	if bundle == nil {
		t.Fatal("nil bundle")
	}
	en := bundle.messages["en"]
	if len(en) == 0 {
		t.Fatal("empty en bundle")
	}
	for _, code := range SupportedLocales {
		if _, ok := bundle.messages[code]; !ok {
			t.Errorf("supported locale %q has no JSON file in server/i18n/locales/", code)
		}
	}
	for code, m := range bundle.messages {
		if code == DefaultLocale {
			continue
		}
		for k, enVal := range en {
			gotVal, ok := m[k]
			if !ok {
				t.Errorf("locale %q missing key %q (present in en)", code, k)
				continue
			}
			enVerbs := strings.Join(extractFmtVerbs(enVal), ",")
			gotVerbs := strings.Join(extractFmtVerbs(gotVal), ",")
			if enVerbs != gotVerbs {
				t.Errorf("locale %q key %q format verbs mismatch: want [%s], got [%s]", code, k, enVerbs, gotVerbs)
			}
		}
		for k := range m {
			if _, ok := en[k]; !ok {
				t.Errorf("locale %q has extra key %q (not in en)", code, k)
			}
		}
	}
}
