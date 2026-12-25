package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalDay(t *testing.T) {
	now := time.Date(2026, 12, 8, 23, 41, 7, 0, time.Local)
	got := localDay(now)
	year, month, day := got.Date()
	if year != 2026 || month != time.December || day != 8 {
		t.Fatalf("localDay() = %v, want 2026-12-08 local midnight", got)
	}
	if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 {
		t.Fatalf("localDay() = %v, want zero time of day", got)
	}
}

func TestRecentDays(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.Local)
	days := recentDays(chartDays, now)
	if len(days) != chartDays {
		t.Fatalf("len(recentDays()) = %d, want %d", len(days), chartDays)
	}
	if !days[len(days)-1].Equal(localDay(now)) {
		t.Fatalf("last day = %v, want today %v", days[len(days)-1], localDay(now))
	}
	for i := 1; i < len(days); i++ {
		want := days[i-1].AddDate(0, 0, 1)
		if !days[i].Equal(want) {
			t.Fatalf("day %d = %v, want %v", i, days[i], want)
		}
	}
}

func TestAggregateByDay(t *testing.T) {
	now := time.Date(2026, 12, 8, 20, 0, 0, 0, time.Local)
	days := recentDays(3, now)
	events := []statEvent{
		{At: days[0], Kind: eventDone, Minutes: 25},
		{At: days[2], Kind: eventDone, Minutes: 50},
		{At: days[2], Kind: eventSkipped},
		{At: days[2].Add(11 * time.Hour), Kind: eventDone, Minutes: 25},
		{At: days[2], Kind: "unknown", Minutes: 999},
		{At: days[2].AddDate(0, 0, 5), Kind: eventDone, Minutes: 999},
	}
	got := aggregateByDay(events, days)
	if len(got) != 3 {
		t.Fatalf("len(aggregateByDay()) = %d, want 3", len(got))
	}
	if got[0].Completed != 1 || got[0].Minutes != 25 || got[0].Skipped != 0 {
		t.Errorf("day 0 = %+v, want 1/25/0", got[0])
	}
	if got[1].Completed != 0 || got[1].Minutes != 0 || got[1].Skipped != 0 {
		t.Errorf("day 1 = %+v, want 0/0/0", got[1])
	}
	if got[2].Completed != 2 || got[2].Minutes != 75 || got[2].Skipped != 1 {
		t.Errorf("day 2 = %+v, want 2/75/1", got[2])
	}
}

func TestSummarize(t *testing.T) {
	now := time.Date(2026, 12, 8, 20, 0, 0, 0, time.Local)
	today := localDay(now)
	events := []statEvent{
		{At: today.AddDate(0, 0, -10), Kind: eventDone, Minutes: 25},
		{At: today, Kind: eventDone, Minutes: 25},
		{At: today.Add(9 * time.Hour), Kind: eventDone, Minutes: 25},
		{At: today.Add(10 * time.Hour), Kind: eventSkipped},
	}
	completed, minutes, skipped := summarize(events, today)
	if completed != 2 || minutes != 50 || skipped != 1 {
		t.Fatalf("summarize(since today) = %d/%d/%d, want 2/50/1", completed, minutes, skipped)
	}
	completed, minutes, skipped = summarize(events, time.Time{})
	if completed != 3 || minutes != 75 || skipped != 1 {
		t.Fatalf("summarize(all) = %d/%d/%d, want 3/75/1", completed, minutes, skipped)
	}
}

func TestHistoryRoundTrip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := recordEvent(eventDone, 25); err != nil {
		t.Fatalf("recordEvent(done): %v", err)
	}
	if err := recordEvent(eventSkipped, 0); err != nil {
		t.Fatalf("recordEvent(skipped): %v", err)
	}
	events, err := readEvents()
	if err != nil {
		t.Fatalf("readEvents(): %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	if events[0].Kind != eventDone || events[0].Minutes != 25 || events[0].At.IsZero() {
		t.Errorf("first event = %+v, want done/25/with timestamp", events[0])
	}
	if events[1].Kind != eventSkipped || events[1].Minutes != 0 {
		t.Errorf("second event = %+v, want skipped/0", events[1])
	}
}

func TestReadEventsSkipsBadLines(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	path, err := historyPath()
	if err != nil {
		t.Fatalf("historyPath(): %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "\nnot json\n" +
		`{"t":"2026-12-08T10:00:00+08:00","k":"unknown"}` + "\n" +
		`{"t":"2026-12-08T11:00:00+08:00","k":"done","m":25}` + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	events, err := readEvents()
	if err != nil {
		t.Fatalf("readEvents(): %v", err)
	}
	if len(events) != 1 || events[0].Kind != eventDone || events[0].Minutes != 25 {
		t.Fatalf("events = %+v, want exactly one valid done event", events)
	}
}

func TestCLILocale(t *testing.T) {
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	if got := cliLocale(); got != "zh-Hans" {
		t.Errorf("cliLocale() with LC_ALL=zh_CN = %q, want zh-Hans", got)
	}
	t.Setenv("LC_ALL", "")
	t.Setenv("LANG", "en_US.UTF-8")
	if got := cliLocale(); got != "" {
		t.Errorf("cliLocale() with LANG=en_US = %q, want source language", got)
	}
}
