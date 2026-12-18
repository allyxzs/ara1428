package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// EVA spacesuit checklist simulator. Each consumable system drains at a
// stated %/hour; endurance is when the first system hits its 20% reserve.
const reservePct = 20.0

type System struct {
	Name            string  `json:"name"`
	LevelPct        float64 `json:"level_pct"`
	RatePctPerHour  float64 `json:"rate_pct_per_hour"`
}
type SuitInput struct {
	PlannedEVAMin    float64  `json:"planned_eva_min"`
	Systems          []System `json:"systems"`
	SuitPressureKPa  float64  `json:"suit_pressure_kpa"`
	LeakKPaPerHour   float64  `json:"leak_kpa_per_hour"`
}
type SystemResult struct {
	Name         string  `json:"name"`
	LevelPct     float64 `json:"level_pct"`
	HoursToReserve float64 `json:"hours_to_reserve"`
	Status       string  `json:"status"`
}
type SuitResult struct {
	Verdict        string         `json:"verdict"`
	EnduranceMin   float64        `json:"endurance_min"`
	LimitingSystem string         `json:"limiting_system"`
	PlannedEVAMin  float64        `json:"planned_eva_min"`
	MarginMin      float64        `json:"margin_min"`
	Systems        []SystemResult `json:"systems"`
	Warnings       []string       `json:"warnings"`
	WarningsCount  int            `json:"warnings_count"`
	Assumptions    string         `json:"assumptions"`
}

func demoInput() SuitInput {
	return SuitInput{PlannedEVAMin: 360, SuitPressureKPa: 29.6, LeakKPaPerHour: 0.05, Systems: []System{
		{"oxygen", 92, 11}, {"battery", 88, 12}, {"coolant_water", 95, 9},
		{"co2_scrubber", 80, 10}, {"comms", 100, 4}}}
}
func round1(x float64) float64 { return math.Round(x*10) / 10 }

func checkSuit(in SuitInput) (SuitResult, error) {
	if in.PlannedEVAMin <= 0 || in.PlannedEVAMin > 1440 {
		return SuitResult{}, fmt.Errorf("planned_eva_min must be 1..1440")
	}
	if len(in.Systems) == 0 {
		return SuitResult{}, fmt.Errorf("at least one system required")
	}
	res := SuitResult{PlannedEVAMin: in.PlannedEVAMin, Warnings: []string{},
		Assumptions: "endurance = first system reaching 20% reserve at stated drain rates"}
	endurance := math.Inf(1)
	for _, s := range in.Systems {
		if s.Name == "" || s.LevelPct < 0 || s.LevelPct > 100 || s.RatePctPerHour <= 0 {
			return SuitResult{}, fmt.Errorf("system %q: level_pct 0..100 and rate_pct_per_hour > 0", s.Name)
		}
		hours := math.Max(0, (s.LevelPct-reservePct)/s.RatePctPerHour)
		status := "go"
		if s.LevelPct <= reservePct {
			status = "no-go"
			res.Warnings = append(res.Warnings, s.Name+" at/below 20% reserve")
		} else if hours*60 < in.PlannedEVAMin {
			status = "caution"
			res.Warnings = append(res.Warnings, s.Name+" reaches reserve before EVA end")
		}
		if hours*60 < endurance {
			endurance = hours * 60
			res.LimitingSystem = s.Name
		}
		res.Systems = append(res.Systems, SystemResult{s.Name, s.LevelPct, round1(hours), status})
	}
	sort.Slice(res.Systems, func(i, j int) bool { return res.Systems[i].HoursToReserve < res.Systems[j].HoursToReserve })
	if in.SuitPressureKPa > 0 && (in.SuitPressureKPa < 25 || in.SuitPressureKPa > 35) {
		res.Warnings = append(res.Warnings, "suit pressure outside 25..35 kPa band")
	}
	if in.LeakKPaPerHour > 0.2 {
		res.Warnings = append(res.Warnings, "leak rate above 0.2 kPa/h")
	}
	res.EnduranceMin = round1(endurance)
	res.MarginMin = round1(endurance - in.PlannedEVAMin)
	res.WarningsCount = len(res.Warnings)
	switch {
	case res.MarginMin < 0:
		res.Verdict = "NO-GO"
	case res.MarginMin < 60 || res.WarningsCount > 0:
		res.Verdict = "GO WITH CAUTION"
	default:
		res.Verdict = "GO"
	}
	return res, nil
}
func demoJSON() []byte {
	r, _ := checkSuit(demoInput())
	b, _ := json.MarshalIndent(map[string]any{"input": demoInput(), "result": r}, "", "  ")
	return b
}
func chartSVG() string {
	r, _ := checkSuit(demoInput())
	max := 1.0
	for _, s := range r.Systems {
		if s.HoursToReserve > max {
			max = s.HoursToReserve
		}
	}
	rows := ""
	for i, s := range r.Systems {
		y := 54 + i*42
		bw := int(430 * s.HoursToReserve / max)
		rows += fmt.Sprintf("<text x=\"20\" y=\"%d\" fill=\"#dbeafe\" font-size=\"15\">%s</text><rect x=\"190\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"7\" fill=\"#e7e5e4\"/><text x=\"%d\" y=\"%d\" fill=\"#eef2f7\" font-size=\"15\">%g h</text>",
			y+17, s.Name, y, bw, 200+bw, y+17, s.HoursToReserve)
	}
	h := 70 + len(r.Systems)*42
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\"><rect width=\"760\" height=\"%d\" fill=\"#0b1220\"/><text x=\"20\" y=\"34\" fill=\"#eef2f7\" font-size=\"21\" font-family=\"sans-serif\">Hours to 20%% reserve by system (demo)</text>%s</svg>\n", h, h, rows)
}
