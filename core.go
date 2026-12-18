package main

import (
	"errors"
	"math"
)

type Leg struct {
	Name       string  `json:"name"`
	DistanceNM float64 `json:"distance_nm"`
	CourseDeg  float64 `json:"course_deg"`
	WindFrom   float64 `json:"wind_from_deg"`
	WindKn     float64 `json:"wind_kn"`
}

type PlanInput struct {
	BoatSpeedKn float64 `json:"boat_speed_kn"`
	Crew        int     `json:"crew"`
	MaxWindKn   float64 `json:"max_wind_kn"`
	Legs        []Leg   `json:"legs"`
}

type Metric struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

type Row struct {
	Name        string  `json:"name"`
	DistanceNM  float64 `json:"distance_nm"`
	PointOfSail string  `json:"point_of_sail"`
	EffKn       float64 `json:"eff_kn"`
	Hours       float64 `json:"hours"`
	Status      string  `json:"status"`
}

type Result struct {
	Agent    string   `json:"agent"`
	Verdict  string   `json:"verdict"`
	Metrics  []Metric `json:"metrics"`
	Warnings []string `json:"warnings"`
	Rows     []Row    `json:"rows"`
}

func DemoInput() PlanInput {
	return PlanInput{BoatSpeedKn: 6, Crew: 3, MaxWindKn: 25, Legs: []Leg{
		{"Baía → Ponta", 18, 40, 20, 14},
		{"Ponta → Ilha", 42, 95, 10, 18},
		{"Ilha → Farol", 36, 160, 15, 22},
		{"Farol → Porto", 24, 230, 200, 8},
	}}
}

// AngleBetween returns the smaller angle (0..180) between two headings.
func AngleBetween(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	if d > 180 {
		d = 360 - d
	}
	return d
}

// PointOfSail names the point of sail and its speed factor for a wind angle.
func PointOfSail(angle float64) (string, float64) {
	switch {
	case angle < 45:
		return "close-hauled", 0.55
	case angle < 90:
		return "close reach", 0.85
	case angle < 135:
		return "beam/broad reach", 1.0
	default:
		return "run", 0.9
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Analyze(in PlanInput) (Result, error) {
	if in.BoatSpeedKn <= 0 || in.MaxWindKn <= 0 || in.Crew < 1 {
		return Result{}, errors.New("boat_speed_kn/max_wind_kn must be positive and crew >= 1")
	}
	if len(in.Legs) == 0 {
		return Result{}, errors.New("legs must be a non-empty list")
	}
	res := Result{Agent: "ara1824", Warnings: []string{}}
	warn := func(code string) {
		for _, w := range res.Warnings {
			if w == code {
				return
			}
		}
		res.Warnings = append(res.Warnings, code)
	}
	var totalNM, totalHours, maxWind float64
	for _, leg := range in.Legs {
		if leg.DistanceNM <= 0 || leg.WindKn < 0 {
			return Result{}, errors.New("leg distance must be positive and wind non-negative")
		}
		angle := AngleBetween(leg.CourseDeg, leg.WindFrom)
		point, factor := PointOfSail(angle)
		windFactor := math.Min(1.15, math.Max(0.5, leg.WindKn/12))
		eff := in.BoatSpeedKn * factor * windFactor
		hours := leg.DistanceNM / eff
		status := "ok"
		if leg.WindKn > in.MaxWindKn {
			status = "blocked"
			warn("w_wind_over_limit")
		}
		if leg.WindKn < 5 {
			warn("w_light_wind")
			if status == "ok" {
				status = "caution"
			}
		}
		if angle < 40 {
			warn("w_upwind_leg")
			if status == "ok" {
				status = "caution"
			}
		}
		totalNM += leg.DistanceNM
		totalHours += hours
		maxWind = math.Max(maxWind, leg.WindKn)
		res.Rows = append(res.Rows, Row{leg.Name, leg.DistanceNM, point, round2(eff), round2(hours), status})
	}
	res.Verdict = "go"
	if len(res.Warnings) > 0 {
		res.Verdict = "caution"
	}
	for _, w := range res.Warnings {
		if w == "w_wind_over_limit" {
			res.Verdict = "no_go"
		}
	}
	res.Metrics = []Metric{
		{"total_nm", round2(totalNM), "nm"},
		{"total_hours", round2(totalHours), "h"},
		{"avg_kn", round2(totalNM / totalHours), "kn"},
		{"max_wind_kn", round2(maxWind), "kn"},
		{"watch_shifts", math.Ceil(totalHours / 4), ""},
	}
	return res, nil
}
