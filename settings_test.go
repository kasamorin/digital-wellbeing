package main

import "testing"

func TestParseMinutes(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"25", 25, true},
		{"  5  ", 5, true},
		{"1", 1, true},
		{"1440", 1440, true},
		{"0", 0, false},
		{"1441", 0, false},
		{"-5", 0, false},
		{"abc", 0, false},
		{"", 0, false},
		{"25.5", 0, false},
	}
	for _, tc := range cases {
		got, err := parseMinutes(tc.in)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("parseMinutes(%q) = (%d, %v), want (%d, ok=%v)",
				tc.in, got, err, tc.want, tc.ok)
		}
	}
}

func TestLanguageIndex(t *testing.T) {
	cases := map[string]int{
		localeSystem:  0,
		localeEnglish: 1,
		localeChinese: 2,
		"de":          0,
	}
	for tag, want := range cases {
		if got := languageIndex(tag); got != want {
			t.Errorf("languageIndex(%q) = %d, want %d", tag, got, want)
		}
	}
}

func TestEndBreakKeyIndex(t *testing.T) {
	cases := map[string]int{
		endBreakCtrlQ:      0,
		endBreakEsc:        1,
		endBreakButtonOnly: 2,
		"unknown":          0,
	}
	for key, want := range cases {
		if got := endBreakKeyIndex(key); got != want {
			t.Errorf("endBreakKeyIndex(%q) = %d, want %d", key, got, want)
		}
	}
}

func TestEndBreakHint(t *testing.T) {
	if endBreakHint(endBreakButtonOnly) != "" {
		t.Error("button-only mode should have no shortcut hint")
	}
	if endBreakHint(endBreakEsc) == "" || endBreakHint(endBreakCtrlQ) == "" {
		t.Error("Esc and Ctrl+Q modes should show a shortcut hint")
	}
}
