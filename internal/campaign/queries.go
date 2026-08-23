package campaign

import "sort"

type TargetStatistics struct {
	ByBand           map[string]int `json:"by_band"`
	HighestPriority  string         `json:"highest_priority"`
	LongestExposure  string         `json:"longest_exposure"`
	DistinctBands    int            `json:"distinct_bands"`
	RequestedSeconds int            `json:"requested_seconds"`
}

func (c *Campaign) TargetStatistics() TargetStatistics {
	result := TargetStatistics{ByBand: make(map[string]int)}
	bestPriority := 99
	longest := -1
	for _, target := range c.Targets {
		result.ByBand[target.Band]++
		result.RequestedSeconds += target.ExposureSeconds
		if target.Priority < bestPriority {
			bestPriority = target.Priority
			result.HighestPriority = target.Name
		}
		if target.ExposureSeconds > longest {
			longest = target.ExposureSeconds
			result.LongestExposure = target.Name
		}
	}
	result.DistinctBands = len(result.ByBand)
	return result
}

func (c *Campaign) TargetsForBand(band string) []Target {
	result := make([]Target, 0)
	for _, target := range c.Targets {
		if target.Band == band {
			result = append(result, target)
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Priority < result[j].Priority
	})
	return result
}

func (c *Campaign) ExposureByBand() map[string]int {
	result := make(map[string]int)
	for _, target := range c.Targets {
		result[target.Band] += target.ExposureSeconds
	}
	return result
}

func (c *Campaign) PlannedTargetNames() []string {
	names := make([]string, 0, len(c.Plan))
	for _, segment := range c.Plan {
		names = append(names, segment.TargetName)
	}
	return names
}

func (c *Campaign) ResultForTarget(name string) (RunResult, bool) {
	for _, result := range c.Runs {
		if result.TargetName == name {
			return result, true
		}
	}
	return RunResult{}, false
}
