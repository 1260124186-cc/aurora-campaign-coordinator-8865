package planner

import (
	"aurora-campaign-coordinator/internal/campaign"
	"encoding/json"
)

func ToCampaignPlan(plan Plan) []campaign.ObservationSegment {
	return append([]campaign.ObservationSegment(nil), plan.Segments...)
}

func SourceVersion(plan Plan) int64    { return plan.SourceVersion }
func Encode(plan Plan) ([]byte, error) { return json.Marshal(plan) }
func SegmentNames(plan Plan) []string {
	names := make([]string, 0, len(plan.Segments))
	for _, seg := range plan.Segments {
		names = append(names, seg.TargetName)
	}
	return names
}
