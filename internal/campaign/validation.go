package campaign

import (
	"fmt"
	"sort"
)

type ValidationIssue struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
type ValidationReport struct {
	Valid  bool              `json:"valid"`
	Issues []ValidationIssue `json:"issues,omitempty"`
}

func (c *Campaign) ValidateForCompilation(profile InstrumentProfile) ValidationReport {
	report := ValidationReport{Valid: true}
	if len(c.Targets) < 2 {
		report.add("targets", "at least two targets are required")
	}
	if c.Status != Draft {
		report.add("status", fmt.Sprintf("expected draft, got %s", c.Status))
	}
	if c.Title == "" {
		report.add("title", "title is required")
	}
	total := 0
	seenBands := map[string]bool{}
	for _, target := range c.Targets {
		total += target.ExposureSeconds
		seenBands[target.Band] = true
		if !profile.SupportsBand(target.Band) {
			report.add("band", "unsupported band: "+target.Band)
		}
	}
	if total > profile.NightCapacitySeconds {
		report.add("exposure", "night capacity exceeded")
	}
	if len(seenBands) == 0 {
		report.add("band", "no observing bands supplied")
	}
	return report
}
func (r *ValidationReport) add(field, message string) {
	r.Valid = false
	r.Issues = append(r.Issues, ValidationIssue{Field: field, Message: message})
}
func (c *Campaign) SortedTargets() []Target {
	targets := append([]Target(nil), c.Targets...)
	sort.SliceStable(targets, func(i, j int) bool {
		if targets[i].Priority == targets[j].Priority {
			return targets[i].Name < targets[j].Name
		}
		return targets[i].Priority < targets[j].Priority
	})
	return targets
}
func (c *Campaign) Summary() map[string]any {
	return map[string]any{"id": c.ID, "title": c.Title, "status": c.Status, "targets": len(c.Targets), "segments": len(c.Plan), "runs": len(c.Runs), "events": len(c.Events), "version": c.Version}
}

type InstrumentProfile struct {
	Name                 string   `json:"name"`
	Bands                []string `json:"bands"`
	NightCapacitySeconds int      `json:"night_capacity_seconds"`
	MaxConcurrentRuns    int      `json:"max_concurrent_runs"`
}

func (p InstrumentProfile) SupportsBand(band string) bool {
	for _, supported := range p.Bands {
		if supported == band {
			return true
		}
	}
	return false
}
func DefaultProfile() InstrumentProfile {
	return InstrumentProfile{Name: "aurora-camera", Bands: []string{"u", "g", "r", "i", "z"}, NightCapacitySeconds: 18000, MaxConcurrentRuns: 3}
}
