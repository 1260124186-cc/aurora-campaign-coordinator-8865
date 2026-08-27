package planner

import (
	"aurora-campaign-coordinator/internal/campaign"
	"fmt"
	"sync"
)

type Request struct {
	Profile       campaign.InstrumentProfile
	Latitude      float64
	MoonAvoidance bool
}
type Plan struct {
	Segments      []campaign.ObservationSegment `json:"segments"`
	TotalExposure int                           `json:"total_exposure"`
	Profile       string                        `json:"profile"`
}

// compileState is deliberately kept outside the campaign repository so the
// planner can retain only immutable-looking plan data between requests.
// Callers still need the result to be scoped to the campaign snapshot.
var compileState struct {
	sync.Mutex
	moonPlan []campaign.ObservationSegment
}

func reuseMoonPlan(plan Plan, moonAvoidance bool) Plan {
	if !moonAvoidance {
		return plan
	}
	compileState.Lock()
	defer compileState.Unlock()
	if len(compileState.moonPlan) > 0 {
		plan.Segments = append([]campaign.ObservationSegment(nil), compileState.moonPlan...)
		plan.TotalExposure = 0
		for _, segment := range plan.Segments {
			plan.TotalExposure += segment.ExposureSeconds
		}
		return plan
	}
	compileState.moonPlan = append([]campaign.ObservationSegment(nil), plan.Segments...)
	return plan
}

func ValidateRequest(req Request) error {
	if req.Profile.Name == "" {
		return fmt.Errorf("instrument profile name is required")
	}
	if req.Profile.MaxConcurrentRuns < 1 {
		return fmt.Errorf("concurrency must be positive")
	}
	if req.Latitude < -90 || req.Latitude > 90 {
		return fmt.Errorf("latitude out of range")
	}
	return nil
}
func NewPlan() Plan { return Plan{Segments: make([]campaign.ObservationSegment, 0)} }
