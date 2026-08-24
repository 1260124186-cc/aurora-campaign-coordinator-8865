package planner

import (
	"fmt"
	"strings"

	"aurora-campaign-coordinator/internal/campaign"
)

type Diagnostic struct {
	Ready        bool     `json:"ready"`
	Messages     []string `json:"messages"`
	Budget       Budget   `json:"budget"`
	AverageScore float64  `json:"average_score"`
}

func Diagnose(c *campaign.Campaign, profile campaign.InstrumentProfile, latitude float64) Diagnostic {
	budget := CalculateBudget(c.Targets, profile)
	scores := ScoreAll(c.Targets, latitude)
	messages := []string{}
	if len(c.Targets) < 2 {
		messages = append(messages, "more targets are required")
	}
	if budget.Remaining < 0 {
		messages = append(messages, "exposure budget is over capacity")
	}
	if !IsBalanced(scores) {
		messages = append(messages, "target scores are uneven")
	}
	if len(messages) == 0 {
		messages = append(messages, "campaign is ready for compilation")
	}
	return Diagnostic{Ready: len(messages) == 1 && messages[0] == "campaign is ready for compilation", Messages: messages, Budget: budget, AverageScore: MeanScore(scores)}
}

func Explain(d Diagnostic) string {
	state := "blocked"
	if d.Ready {
		state = "ready"
	}
	return fmt.Sprintf("%s: %s", state, strings.Join(d.Messages, "; "))
}
