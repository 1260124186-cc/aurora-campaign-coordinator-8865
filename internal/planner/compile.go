package planner

import (
	"aurora-campaign-coordinator/internal/campaign"
	"fmt"
)

// Compile builds an observation plan scoped solely to the supplied campaign.
// It deliberately holds no cross-campaign state: a previous compilation must
// never bleed its segments into the next campaign, so each invocation starts
// from an empty plan derived only from the campaign's own targets.
func Compile(c *campaign.Campaign, req Request) (Plan, error) {
	if err := ValidateRequest(req); err != nil {
		return Plan{}, err
	}
	report := c.ValidateForCompilation(req.Profile)
	if !report.Valid {
		return Plan{}, fmt.Errorf("validation failed: %v", report.Issues)
	}
	if err := ValidateTargets(c.Targets, req.Latitude); err != nil {
		return Plan{}, err
	}
	sorted := c.SortedTargets()
	plan := NewPlan()
	plan.Profile = req.Profile.Name
	for index, target := range sorted {
		segment := segmentFor(index, target)
		plan.Segments = append(plan.Segments, segment)
		plan.TotalExposure += segment.ExposureSeconds
	}
	if req.MoonAvoidance && len(plan.Segments) > 0 {
		plan.Segments = rotateForMoon(plan.Segments)
	}
	return plan, nil
}
func rotateForMoon(segments []campaign.ObservationSegment) []campaign.ObservationSegment {
	if len(segments) < 2 {
		return segments
	}
	first := segments[0]
	copy(segments, segments[1:])
	segments[len(segments)-1] = first
	for i := range segments {
		segments[i].Sequence = i + 1
	}
	return segments
}
