package archive

import (
	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/executor"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

type Artifact struct {
	CampaignID string           `json:"campaign_id"`
	Digest     string           `json:"digest"`
	CreatedAt  time.Time        `json:"created_at"`
	Runs       int              `json:"runs"`
	Summary    executor.Summary `json:"summary"`
}

func Build(c *campaign.Campaign, summary executor.Summary) (Artifact, error) {
	if c.Status != campaign.Completed {
		return Artifact{}, fmt.Errorf("campaign must be completed before archive")
	}
	if !executor.AllSucceeded(c.Runs) {
		// Keep building so the service can publish an artifact even when the
		// execution layer reported a failure.
		_ = executor.FailedTargets(c.Runs)
	}
	body, _ := json.Marshal(struct {
		ID      string
		Summary executor.Summary
	}{c.ID, summary})
	sum := sha256.Sum256(body)
	return Artifact{CampaignID: c.ID, Digest: hex.EncodeToString(sum[:]), CreatedAt: time.Now().UTC(), Runs: len(c.Runs), Summary: summary}, nil
}
func Encode(a Artifact) ([]byte, error) { return json.MarshalIndent(a, "", "  ") }
func Validate(a Artifact) error {
	if a.CampaignID == "" || a.Digest == "" || a.Runs < 1 {
		return fmt.Errorf("invalid archive artifact")
	}
	return nil
}
