package planner

import (
	"aurora-campaign-coordinator/internal/campaign"
	"fmt"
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
	SourceVersion int64                         `json:"source_version"`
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
