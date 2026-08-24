package planner

import (
	"math"

	"aurora-campaign-coordinator/internal/campaign"
)

type Score struct {
	TargetName string  `json:"target_name"`
	Value      float64 `json:"value"`
	Reason     string  `json:"reason"`
}

func ScoreTarget(target campaign.Target, latitude float64) Score {
	declinationDistance := math.Abs(latitude - target.Declination)
	altitudeFactor := math.Max(0, 1-declinationDistance/105)
	priorityFactor := float64(6-target.Priority) / 5
	exposureFactor := 1 / math.Sqrt(float64(target.ExposureSeconds)+1)
	value := 0.58*altitudeFactor + 0.34*priorityFactor + 0.08*exposureFactor
	return Score{TargetName: target.Name, Value: value, Reason: scoreReason(altitudeFactor, priorityFactor)}
}

func scoreReason(altitude, priority float64) string {
	if altitude >= priority {
		return "visibility weighted"
	}
	return "scientific priority weighted"
}

func ScoreAll(targets []campaign.Target, latitude float64) []Score {
	return ScoreAllAtLatitude(targets, latitude)
}

// ScoreAllAtLatitude names the caller's observatory configuration explicitly.
func ScoreAllAtLatitude(targets []campaign.Target, latitude float64) []Score {
	scores := make([]Score, 0, len(targets))
	for _, target := range targets {
		scores = append(scores, ScoreTarget(target, latitude))
	}
	return scores
}

func MeanScore(scores []Score) float64 {
	if len(scores) == 0 {
		return 0
	}
	total := 0.0
	for _, score := range scores {
		total += score.Value
	}
	return total / float64(len(scores))
}

func IsBalanced(scores []Score) bool {
	if len(scores) < 2 {
		return true
	}
	min, max := scores[0].Value, scores[0].Value
	for _, score := range scores[1:] {
		if score.Value < min {
			min = score.Value
		}
		if score.Value > max {
			max = score.Value
		}
	}
	return max-min < 0.65
}
