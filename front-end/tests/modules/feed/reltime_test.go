package feed_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/shared/i18n"
)

var relNow = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

func ageOf(d time.Duration) feed.RelTime {
	return feed.RelativeTime(relNow.Add(-d), relNow)
}

func TestRelativeTime_JustNowBelowOneMinute(t *testing.T) {
	for _, age := range []time.Duration{0, 59 * time.Second} {
		got := ageOf(age)
		if got.Key != "feed.time.now" || got.Date != "" {
			t.Errorf("age %v: got %+v, want key feed.time.now and no date", age, got)
		}
	}
}

func TestRelativeTime_MinutesFromSixtySeconds(t *testing.T) {
	got := ageOf(60 * time.Second)
	if got.Key != "feed.time.minutes" || got.N != 1 {
		t.Errorf("got %+v, want feed.time.minutes with N=1", got)
	}
}

func TestRelativeTime_LastSecondOfMinutes(t *testing.T) {
	got := ageOf(59*time.Minute + 59*time.Second)
	if got.Key != "feed.time.minutes" || got.N != 59 {
		t.Errorf("got %+v, want feed.time.minutes with N=59", got)
	}
}

func TestRelativeTime_HoursFromSixtyMinutes(t *testing.T) {
	got := ageOf(60 * time.Minute)
	if got.Key != "feed.time.hours" || got.N != 1 {
		t.Errorf("got %+v, want feed.time.hours with N=1", got)
	}
}

func TestRelativeTime_LastMinuteOfHours(t *testing.T) {
	got := ageOf(23*time.Hour + 59*time.Minute)
	if got.Key != "feed.time.hours" || got.N != 23 {
		t.Errorf("got %+v, want feed.time.hours with N=23", got)
	}
}

func TestRelativeTime_DateFromTwentyFourHours(t *testing.T) {
	got := ageOf(24 * time.Hour)
	if got.Key != "" || got.Date != "15/12/2026" {
		t.Errorf("got %+v, want date 15/12/2026 and no key", got)
	}
}

func TestRelativeTime_FutureIsJustNow(t *testing.T) {
	for _, ahead := range []time.Duration{time.Second, 24 * time.Hour} {
		got := feed.RelativeTime(relNow.Add(ahead), relNow)
		if got.Key != "feed.time.now" || got.Date != "" {
			t.Errorf("ahead %v: got %+v, want feed.time.now", ahead, got)
		}
	}
}

func TestRelativeTime_DateUsesSaoPauloZone(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	cases := []struct{ created, want string }{
		{"2026-12-17T02:30:00Z", "16/12/2026"}, // 23:30 on the 16th in Sao Paulo
		{"2026-12-17T02:59:59Z", "16/12/2026"}, // last second before local midnight
		{"2026-12-17T03:00:00Z", "17/12/2026"}, // local midnight
		{"2026-12-16T23:59:00Z", "16/12/2026"}, // 20:59 local
	}
	for _, c := range cases {
		created, err := time.Parse(time.RFC3339, c.created)
		if err != nil {
			t.Fatal(err)
		}
		if got := feed.RelativeTime(created, now); got.Date != c.want {
			t.Errorf("created %s: date %q, want %q", c.created, got.Date, c.want)
		}
	}
}

func TestRelativeTime_CatalogKeys(t *testing.T) {
	catalog := i18n.Default()
	for _, key := range []string{"feed.time.now", "feed.time.minutes", "feed.time.hours"} {
		text, ok := catalog[key]
		if !ok || text == "" {
			t.Fatalf("catalog key %s is missing", key)
		}
		want := 0
		if key != "feed.time.now" {
			want = 1
		}
		if got := strings.Count(text, "%d"); got != want {
			t.Errorf("%s = %q holds %d %%d verbs, want %d", key, text, got, want)
		}
	}
}

func TestRelativeTime_DoesNotReadTheClock(t *testing.T) {
	src, err := os.ReadFile("../../../src/modules/feed/reltime.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src), "time.Now(") {
		t.Error("reltime.go calls time.Now(); the clock must be a parameter")
	}
}
