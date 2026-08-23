package planner

import "aurora-campaign-coordinator/internal/campaign"

type Budget struct {
	Used      int `json:"used"`
	Capacity  int `json:"capacity"`
	Remaining int `json:"remaining"`
}

func CalculateBudget(targets []campaign.Target, profile campaign.InstrumentProfile) Budget {
	used := 0
	for _, t := range targets {
		used += t.ExposureSeconds
	}
	return Budget{Used: used, Capacity: profile.NightCapacitySeconds, Remaining: profile.NightCapacitySeconds - used}
}
func Fits(targets []campaign.Target, profile campaign.InstrumentProfile) bool {
	return CalculateBudget(targets, profile).Remaining >= 0
}
func LargestTarget(targets []campaign.Target) campaign.Target {
	var result campaign.Target
	for _, t := range targets {
		if t.ExposureSeconds > result.ExposureSeconds {
			result = t
		}
	}
	return result
}
