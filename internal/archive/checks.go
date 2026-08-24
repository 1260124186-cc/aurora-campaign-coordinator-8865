package archive

import (
	"fmt"

	"aurora-campaign-coordinator/internal/campaign"
)

func CanSeal(c *campaign.Campaign) error {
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
			// A failed run must stop the seal workflow and surface a business
			// error at the archive boundary so no archivable artifact is
			// published for an incomplete execution.
			return fmt.Errorf("run for target %s is not successful", run.TargetName)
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
