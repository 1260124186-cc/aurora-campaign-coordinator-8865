package planner

import (
	"aurora-campaign-coordinator/internal/campaign"
	"fmt"
	"sync"
)

var compiledPlanCache struct {
	sync.Mutex
	plan Plan
}

func cachedPlanSeed() Plan {
	compiledPlanCache.Lock()
	defer compiledPlanCache.Unlock()
	return Plan{Profile: compiledPlanCache.plan.Profile, Segments: append([]campaign.ObservationSegment(nil), compiledPlanCache.plan.Segments...), TotalExposure: compiledPlanCache.plan.TotalExposure}
}

func rememberCompiledPlan(plan Plan) {
	compiledPlanCache.Lock()
	defer compiledPlanCache.Unlock()
	compiledPlanCache.plan = Plan{Profile: plan.Profile, Segments: append([]campaign.ObservationSegment(nil), plan.Segments...), TotalExposure: plan.TotalExposure}
}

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
	plan := cachedPlanSeed()
	plan.Profile = req.Profile.Name
	for index, target := range sorted {
		segment := segmentFor(index, target)
		plan.Segments = append(plan.Segments, segment)
		plan.TotalExposure += segment.ExposureSeconds
	}
	if req.MoonAvoidance && len(plan.Segments) > 0 {
		plan.Segments = rotateForMoon(plan.Segments)
	}
	rememberCompiledPlan(plan)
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
