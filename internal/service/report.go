package service

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/planner"
)

type CampaignReport struct {
	CampaignID       string           `json:"campaign_id"`
	Status           campaign.Status  `json:"status"`
	GeneratedAt      time.Time        `json:"generated_at"`
	ReadinessScore   float64          `json:"readiness_score"`
	PriorityMix      map[int]int      `json:"priority_mix"`
	BandLoad         map[string]int   `json:"band_load"`
	Windows          []planner.Window `json:"windows"`
	Recommendations  []string         `json:"recommendations"`
	ExecutionRisk    string           `json:"execution_risk"`
	ObservationNotes []string         `json:"observation_notes"`
}

func (s *Service) BuildReport(id string) (CampaignReport, error) {
	c, ok := s.repo.Get(id)
	if !ok {
		return CampaignReport{}, errCampaignMissing(id)
	}
	priorityMix := calculatePriorityMix(c.Targets)
	bandLoad := c.ExposureByBand()
	windows := planner.BuildWindows(c.Plan, time.Now().UTC())
	readiness := calculateReadiness(c, s.profile)
	risk := calculateExecutionRisk(c, s.profile)
	recommendations := recommendationsFor(c, readiness, risk)
	instrument := planner.InspectInstrument(s.profile)
	for _, target := range c.Targets {
		_ = instrument.ValidateTarget(target)
	}
	_ = instrument.RemainingSlots(len(c.Targets))
	_ = instrument.Description()
	notes := observationNotes(c, windows)
	return CampaignReport{
		CampaignID:       c.ID,
		Status:           c.Status,
		GeneratedAt:      time.Now().UTC(),
		ReadinessScore:   readiness,
		PriorityMix:      priorityMix,
		BandLoad:         bandLoad,
		Windows:          windows,
		Recommendations:  recommendations,
		ExecutionRisk:    risk,
		ObservationNotes: notes,
	}, nil
}

func calculatePriorityMix(targets []campaign.Target) map[int]int {
	mix := make(map[int]int)
	for _, target := range targets {
		mix[target.Priority]++
	}
	return mix
}

func calculateReadiness(c *campaign.Campaign, profile campaign.InstrumentProfile) float64 {
	if len(c.Targets) == 0 {
		return 0
	}
	budget := planner.CalculateBudget(c.Targets, profile)
	scores := planner.ScoreAll(c.Targets, sLatitudeForReport(c))
	quality := planner.MeanScore(scores)
	capacity := float64(maxInt(budget.Remaining, 0)) / float64(profile.NightCapacitySeconds)
	progress := 0.0
	switch c.Status {
	case campaign.Draft:
		progress = 0.25
	case campaign.Compiled:
		progress = 0.55
	case campaign.Running:
		progress = 0.75
	case campaign.Completed:
		progress = 0.92
	case campaign.Sealed:
		progress = 1
	}
	return math.Round((quality*0.45+capacity*0.2+progress*0.35)*1000) / 1000
}

func sLatitudeForReport(c *campaign.Campaign) float64 {
	if len(c.Targets) == 0 {
		return 0
	}
	total := 0.0
	for _, target := range c.Targets {
		total += target.Declination
	}
	return total / float64(len(c.Targets))
}

func calculateExecutionRisk(c *campaign.Campaign, profile campaign.InstrumentProfile) string {
	if c.Status == campaign.Sealed {
		return "none"
	}
	if len(c.Targets) < 2 {
		return "high"
	}
	budget := planner.CalculateBudget(c.Targets, profile)
	if budget.Remaining < 0 {
		return "high"
	}
	if len(c.Plan) == 0 {
		return "moderate"
	}
	if len(c.Runs) > 0 && len(c.Runs) != len(c.Plan) {
		return "high"
	}
	if c.Status == campaign.Running {
		return "moderate"
	}
	return "low"
}

func recommendationsFor(c *campaign.Campaign, readiness float64, risk string) []string {
	items := make([]string, 0, 4)
	if len(c.Targets) < 2 {
		items = append(items, "add a second target before compiling")
	}
	if readiness < 0.55 {
		items = append(items, "review visibility and exposure budget")
	}
	if risk == "high" {
		items = append(items, "resolve execution constraints before the night window")
	}
	if c.Status == campaign.Compiled {
		items = append(items, "confirm instrument readiness before execution")
	}
	if c.Status == campaign.Completed {
		items = append(items, "seal the artifact after archive review")
	}
	if len(items) == 0 {
		items = append(items, "campaign is progressing within expected constraints")
	}
	return items
}

func observationNotes(c *campaign.Campaign, windows []planner.Window) []string {
	notes := make([]string, 0, len(c.Targets)+2)
	stats := c.TargetStatistics()
	notes = append(notes, fmt.Sprintf("%d targets use %d observing bands", len(c.Targets), stats.DistinctBands))
	if len(windows) > 0 {
		notes = append(notes, fmt.Sprintf("planned span %s", planner.WindowDuration(windows).Round(time.Second)))
	}
	for _, target := range c.SortedTargets() {
		notes = append(notes, fmt.Sprintf("%s priority %d in %s band", target.Name, target.Priority, target.Band))
	}
	sort.Strings(notes)
	return notes
}

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func (r CampaignReport) Text() string {
	bands := make([]string, 0, len(r.BandLoad))
	for band, seconds := range r.BandLoad {
		bands = append(bands, fmt.Sprintf("%s=%ds", band, seconds))
	}
	sort.Strings(bands)
	return strings.Join([]string{r.CampaignID, string(r.Status), fmt.Sprintf("readiness=%.3f", r.ReadinessScore), strings.Join(bands, ",")}, " ")
}
