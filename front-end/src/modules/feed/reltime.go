package feed

import (
	"time"
	_ "time/tzdata" // the zone must load even where the OS has no tz database
)

// RelTime is a post time ready to render: either a catalog Key (with N for
// the keys that hold a %d verb) or, past 24 hours, a formatted Date.
type RelTime struct {
	Key  string
	N    int
	Date string
}

var saoPaulo = mustLoadZone("America/Sao_Paulo")

func mustLoadZone(name string) *time.Location {
	zone, err := time.LoadLocation(name)
	if err != nil {
		panic("feed: cannot load zone " + name + ": " + err.Error())
	}
	return zone
}

// RelativeTime describes createdAt relative to now. A createdAt in the future
// counts as "now".
func RelativeTime(createdAt, now time.Time) RelTime {
	age := now.Sub(createdAt)
	switch {
	case age < time.Minute:
		return RelTime{Key: "feed.time.now"}
	case age < time.Hour:
		return RelTime{Key: "feed.time.minutes", N: int(age / time.Minute)}
	case age < 24*time.Hour:
		return RelTime{Key: "feed.time.hours", N: int(age / time.Hour)}
	default:
		return RelTime{Date: createdAt.In(saoPaulo).Format("02/01/2006")}
	}
}
