package catalog

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type SelectionPolicy struct {
	Latitude          float64
	AllowedBands      []string
	MaximumMagnitude  float64
	MinimumAltitude   float64
	RequireVisibility bool
}

type SelectionDecision struct {
	Entry     Entry   `json:"entry"`
	Eligible  bool    `json:"eligible"`
	Altitude  float64 `json:"altitude"`
	Airmass   float64 `json:"airmass"`
	Score     float64 `json:"score"`
	Rejection string  `json:"rejection,omitempty"`
}

func DefaultSelectionPolicy(latitude float64) SelectionPolicy {
	return SelectionPolicy{
		Latitude:          latitude,
		AllowedBands:      []string{"u", "g", "r", "i", "z"},
		MaximumMagnitude:  6,
		MinimumAltitude:   15,
		RequireVisibility: true,
	}
}

func (p SelectionPolicy) Validate() error {
	if p.Latitude < -90 || p.Latitude > 90 {
		return fmt.Errorf("latitude must be in [-90,90]")
	}
	if p.MaximumMagnitude < -30 || p.MaximumMagnitude > 40 {
		return fmt.Errorf("maximum magnitude is outside supported range")
	}
	if p.MinimumAltitude < 0 || p.MinimumAltitude >= 90 {
		return fmt.Errorf("minimum altitude must be in [0,90)")
	}
	for _, band := range p.AllowedBands {
		if !validBand(band) {
			return fmt.Errorf("unsupported allowed band %q", band)
		}
	}
	return nil
}

func Evaluate(entries []Entry, policy SelectionPolicy) ([]SelectionDecision, error) {
	if err := policy.Validate(); err != nil {
		return nil, err
	}
	decisions := make([]SelectionDecision, 0, len(entries))
	for _, entry := range entries {
		decision := evaluateOne(entry, policy)
		decisions = append(decisions, decision)
	}
	sort.SliceStable(decisions, func(i, j int) bool {
		if decisions[i].Eligible != decisions[j].Eligible {
			return decisions[i].Eligible
		}
		if decisions[i].Score == decisions[j].Score {
			return decisions[i].Entry.Name < decisions[j].Entry.Name
		}
		return decisions[i].Score > decisions[j].Score
	})
	return decisions, nil
}

func EligibleEntries(decisions []SelectionDecision) []Entry {
	entries := make([]Entry, 0, len(decisions))
	for _, decision := range decisions {
		if decision.Eligible {
			entries = append(entries, decision.Entry)
		}
	}
	return entries
}

func RejectedEntries(decisions []SelectionDecision) map[string]string {
	rejected := make(map[string]string)
	for _, decision := range decisions {
		if !decision.Eligible {
			rejected[decision.Entry.Name] = decision.Rejection
		}
	}
	return rejected
}

func RecommendedTargets(entries []Entry, policy SelectionPolicy, limit int) ([]Entry, error) {
	if limit < 1 {
		return nil, fmt.Errorf("limit must be positive")
	}
	decisions, err := Evaluate(entries, policy)
	if err != nil {
		return nil, err
	}
	eligible := EligibleEntries(decisions)
	if len(eligible) > limit {
		eligible = eligible[:limit]
	}
	return eligible, nil
}

func evaluateOne(entry Entry, policy SelectionPolicy) SelectionDecision {
	altitude := AltitudeAtMeridian(entry, policy.Latitude)
	decision := SelectionDecision{
		Entry:    entry,
		Altitude: altitude,
		Airmass:  Airmass(entry, policy.Latitude),
	}
	if !validBand(entry.RecommendedBand) {
		decision.Rejection = "entry has unsupported recommended band"
		return decision
	}
	if len(policy.AllowedBands) > 0 && !containsBand(policy.AllowedBands, entry.RecommendedBand) {
		decision.Rejection = "recommended band is not allowed"
		return decision
	}
	if entry.Magnitude > policy.MaximumMagnitude {
		decision.Rejection = "target is dimmer than maximum magnitude"
		return decision
	}
	if policy.RequireVisibility && !Visible(entry, policy.Latitude) {
		decision.Rejection = "target is not visible at latitude"
		return decision
	}
	if altitude < policy.MinimumAltitude {
		decision.Rejection = "target is below minimum altitude"
		return decision
	}
	decision.Eligible = true
	decision.Score = SelectionScore(entry, altitude)
	return decision
}

func AltitudeAtMeridian(entry Entry, latitude float64) float64 {
	if latitude < -90 || latitude > 90 {
		return 0
	}
	altitude := 90 - math.Abs(latitude-entry.Declination)
	return math.Max(0, math.Min(90, altitude))
}

func SelectionScore(entry Entry, altitude float64) float64 {
	brightness := math.Max(0, 8-entry.Magnitude)
	altitudeFactor := math.Max(0, math.Min(1, altitude/90))
	bandBonus := map[string]float64{"u": 0.75, "g": 1, "r": 0.95, "i": 0.85, "z": 0.8}[strings.ToLower(entry.RecommendedBand)]
	return math.Round((brightness*altitudeFactor+bandBonus)*1000) / 1000
}

func PartitionByVisibility(entries []Entry, latitude float64) (visible []Entry, hidden []Entry) {
	for _, entry := range entries {
		if Visible(entry, latitude) {
			visible = append(visible, entry)
			continue
		}
		hidden = append(hidden, entry)
	}
	return visible, hidden
}

func containsBand(bands []string, wanted string) bool {
	for _, band := range bands {
		if strings.EqualFold(strings.TrimSpace(band), wanted) {
			return true
		}
	}
	return false
}

func validBand(band string) bool {
	switch strings.ToLower(strings.TrimSpace(band)) {
	case "u", "g", "r", "i", "z":
		return true
	default:
		return false
	}
}
