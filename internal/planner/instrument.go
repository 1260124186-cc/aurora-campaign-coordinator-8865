package planner

import (
	"fmt"
	"sort"

	"aurora-campaign-coordinator/internal/campaign"
)

type InstrumentStatus struct {
	ProfileName      string   `json:"profile_name"`
	SupportedBands   []string `json:"supported_bands"`
	NightCapacity    int      `json:"night_capacity"`
	ConcurrentRuns   int      `json:"concurrent_runs"`
	CalibrationReady bool     `json:"calibration_ready"`
}

func InspectInstrument(profile campaign.InstrumentProfile) InstrumentStatus {
	bands := append([]string(nil), profile.Bands...)
	sort.Strings(bands)
	ready := profile.Name != "" && profile.NightCapacitySeconds > 0 && profile.MaxConcurrentRuns > 0 && len(bands) > 0
	return InstrumentStatus{ProfileName: profile.Name, SupportedBands: bands, NightCapacity: profile.NightCapacitySeconds, ConcurrentRuns: profile.MaxConcurrentRuns, CalibrationReady: ready}
}

func (s InstrumentStatus) ValidateTarget(target campaign.Target) error {
	if !s.CalibrationReady {
		return fmt.Errorf("instrument is not calibrated")
	}
	for _, band := range s.SupportedBands {
		if band == target.Band {
			return nil
		}
	}
	return fmt.Errorf("band %s is unavailable", target.Band)
}

func (s InstrumentStatus) RemainingSlots(targets int) int {
	if targets <= 0 {
		return s.ConcurrentRuns
	}
	remaining := s.ConcurrentRuns - targets
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (s InstrumentStatus) Description() string {
	return fmt.Sprintf("%s supports %d bands with %d seconds", s.ProfileName, len(s.SupportedBands), s.NightCapacity)
}
