package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type Checkin struct {
	Date    string  `json:"date"`
	Mood    float64 `json:"mood"`
	Energy  float64 `json:"energy"`
	SleepH  float64 `json:"sleep_h"`
	Support bool    `json:"support"`
}
type ImportantDate struct {
	Label string `json:"label"`
	Date  string `json:"date"`
}
type Input struct {
	Checkins       []Checkin       `json:"checkins"`
	ImportantDates []ImportantDate `json:"important_dates"`
}
type Item struct {
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Value  string `json:"value"`
}
type Summary struct {
	KPIs        [4]string `json:"kpis"`
	Items       []Item    `json:"items"`
	NoteKey     string    `json:"note_key"`
	Count       int       `json:"count"`
	MeanMood    float64   `json:"mean_mood"`
	MeanEnergy  float64   `json:"mean_energy"`
	MeanSleep   float64   `json:"mean_sleep_h"`
	Streak      int       `json:"streak"`
	SupportDays int       `json:"support_days"`
	Upcoming    []string  `json:"upcoming"`
	Bars        []Bar     `json:"-"`
}
type Bar struct {
	Label string
	Value float64
}

const dateLayout = "2006-01-02"

func analyze(in Input) (Summary, error) {
	if len(in.Checkins) == 0 {
		return Summary{}, fmt.Errorf("checkins must not be empty")
	}
	days := map[string]bool{}
	var mood, energy, sleep float64
	supportDays := 0
	var last time.Time
	for _, c := range in.Checkins {
		d, err := time.Parse(dateLayout, c.Date)
		if err != nil {
			return Summary{}, fmt.Errorf("bad date %q", c.Date)
		}
		if c.Mood < 1 || c.Mood > 5 || c.Energy < 1 || c.Energy > 5 {
			return Summary{}, fmt.Errorf("mood/energy must be 1..5")
		}
		if c.SleepH < 0 || c.SleepH > 24 {
			return Summary{}, fmt.Errorf("sleep_h must be 0..24")
		}
		days[c.Date] = true
		mood += c.Mood
		energy += c.Energy
		sleep += c.SleepH
		if c.Support {
			supportDays++
		}
		if d.After(last) {
			last = d
		}
	}
	n := float64(len(in.Checkins))
	streak := 0
	for d := last; days[d.Format(dateLayout)]; d = d.AddDate(0, 0, -1) {
		streak++
	}
	sorted := append([]Checkin(nil), in.Checkins...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Date > sorted[j].Date })
	s := Summary{Count: len(in.Checkins), MeanMood: mood / n, MeanEnergy: energy / n,
		MeanSleep: sleep / n, Streak: streak, SupportDays: supportDays, Upcoming: []string{}}
	for _, c := range sorted {
		sup := "no support noted"
		if c.Support {
			sup = "support noted"
		}
		s.Items = append(s.Items, Item{Label: c.Date,
			Detail: fmt.Sprintf("energy %.0f/5 · sleep %.1fh · %s", c.Energy, c.SleepH, sup),
			Value:  fmt.Sprintf("%.0f/5", c.Mood)})
		s.Bars = append([]Bar{{Label: c.Date, Value: c.Mood}}, s.Bars...)
	}
	for _, imp := range in.ImportantDates {
		d, err := time.Parse(dateLayout, imp.Date)
		if err != nil || imp.Label == "" {
			return Summary{}, fmt.Errorf("bad important date")
		}
		diff := int(d.Sub(last).Hours() / 24)
		if diff >= 0 && diff <= 60 {
			s.Upcoming = append(s.Upcoming, fmt.Sprintf("%s in %dd", imp.Label, diff))
			s.Items = append(s.Items, Item{Label: imp.Label, Detail: "important date " + imp.Date,
				Value: fmt.Sprintf("in %dd", diff)})
		}
	}
	switch {
	case s.MeanSleep < 6.5:
		s.NoteKey = "note_rest"
	case supportDays == 0:
		s.NoteKey = "note_connect"
	default:
		s.NoteKey = "note_steady"
	}
	s.KPIs = [4]string{fmt.Sprint(s.Count), fmt.Sprintf("%.2f", s.MeanMood),
		fmt.Sprintf("%.2f", s.MeanSleep), fmt.Sprint(s.Streak)}
	return s, nil
}

func analyzeJSON(text string) (Summary, error) {
	var in Input
	if err := json.Unmarshal([]byte(text), &in); err != nil {
		return Summary{}, err
	}
	return analyze(in)
}

const demoJSON = "{\"checkins\": [{\"date\": \"2026-12-11\", \"mood\": 2, \"energy\": 2, \"sleep_h\": 5.5, \"support\": false}, {\"date\": \"2026-12-12\", \"mood\": 2, \"energy\": 1, \"sleep_h\": 6.0, \"support\": true}, {\"date\": \"2026-12-13\", \"mood\": 3, \"energy\": 2, \"sleep_h\": 6.5, \"support\": false}, {\"date\": \"2026-12-14\", \"mood\": 3, \"energy\": 3, \"sleep_h\": 7.0, \"support\": true}, {\"date\": \"2026-12-15\", \"mood\": 2, \"energy\": 2, \"sleep_h\": 5.0, \"support\": false}, {\"date\": \"2026-12-16\", \"mood\": 3, \"energy\": 2, \"sleep_h\": 6.5, \"support\": true}, {\"date\": \"2026-12-17\", \"mood\": 3, \"energy\": 3, \"sleep_h\": 7.0, \"support\": true}], \"important_dates\": [{\"label\": \"Birthday\", \"date\": \"2027-01-05\"}, {\"label\": \"First trip together\", \"date\": \"2027-03-20\"}]}"

func demo() Summary {
	s, err := analyzeJSON(demoJSON)
	if err != nil {
		panic(err)
	}
	return s
}
