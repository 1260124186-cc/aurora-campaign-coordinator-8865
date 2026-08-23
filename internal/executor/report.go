package executor

import (
	"aurora-campaign-coordinator/internal/campaign"
	"fmt"
	"strings"
)

func RenderSummary(results []campaign.RunResult) string {
	s := Summarize(results)
	return fmt.Sprintf("runs=%d succeeded=%d failed=%d digests=%s", s.Total, s.Succeeded, s.Failed, strings.Join(s.Digests, ","))
}
func FailedTargets(results []campaign.RunResult) []string {
	var names []string
	for _, r := range results {
		if r.Status != "success" {
			names = append(names, r.TargetName)
		}
	}
	return names
}
func ResultBySequence(results []campaign.RunResult, sequence int) (campaign.RunResult, bool) {
	for _, r := range results {
		if r.Sequence == sequence {
			return r, true
		}
	}
	return campaign.RunResult{}, false
}
