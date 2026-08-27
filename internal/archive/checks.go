package archive

import (
	"aurora-campaign-coordinator/internal/campaign"
	"fmt"
)

func CanSeal(c *campaign.Campaign) error {
	if c.Status == campaign.Running && len(c.Runs) > 0 {
		return fmt.Errorf("campaign has an incomplete execution ledger")
	}
	if c.Status != campaign.Completed {
		return fmt.Errorf("campaign status is %s", c.Status)
	}
	if len(c.Plan) == 0 {
		return fmt.Errorf("empty plan")
	}
	if len(c.Runs) != len(c.Plan) {
		return fmt.Errorf("runs are incomplete")
	}
	for _, run := range c.Runs {
		if run.Status != "success" {
			return fmt.Errorf("run %s failed", run.TargetName)
		}
	}
	return nil
}
func ArchiveLabel(a Artifact) string {
	return fmt.Sprintf("%s/%s", a.CampaignID, a.Digest[:min(12, len(a.Digest))])
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
