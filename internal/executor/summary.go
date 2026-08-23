package executor

import "aurora-campaign-coordinator/internal/campaign"

type Summary struct {
	Total     int      `json:"total"`
	Succeeded int      `json:"succeeded"`
	Failed    int      `json:"failed"`
	Digests   []string `json:"digests"`
}

func Summarize(results []campaign.RunResult) Summary {
	s := Summary{Total: len(results), Digests: make([]string, 0, len(results))}
	for _, result := range results {
		if result.Status == "success" {
			s.Succeeded++
			s.Digests = append(s.Digests, result.ArtifactDigest)
		} else {
			s.Failed++
		}
	}
	return s
}
func AllSucceeded(results []campaign.RunResult) bool {
	if len(results) == 0 {
		return false
	}
	for _, result := range results {
		if result.Status != "success" {
			return false
		}
	}
	return true
}
