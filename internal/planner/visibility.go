package planner

import (
	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/catalog"
	"fmt"
)

func ValidateTargets(targets []campaign.Target, latitude float64) error {
	for _, target := range targets {
		entry := catalog.Entry{Name: target.Name, RightAscension: target.RightAscension, Declination: target.Declination}
		if !catalog.Visible(entry, latitude) {
			return fmt.Errorf("target %s is below visibility limit", target.Name)
		}
	}
	return nil
}
func normalizeBand(band string) string {
	if band == "" {
		return "r"
	}
	return band
}
func segmentFor(index int, target campaign.Target) campaign.ObservationSegment {
	return campaign.ObservationSegment{Sequence: index + 1, TargetName: target.Name, Band: normalizeBand(target.Band), ExposureSeconds: target.ExposureSeconds}
}
