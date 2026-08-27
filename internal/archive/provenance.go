package archive

import (
	"sort"
	"strings"

	"aurora-campaign-coordinator/internal/campaign"
)

type Provenance struct {
	CampaignID string   `json:"campaign_id"`
	Targets    []string `json:"targets"`
	Bands      []string `json:"bands"`
	Events     int      `json:"events"`
}

func BuildProvenance(c *campaign.Campaign) Provenance {
	targets := make([]string, 0, len(c.Targets))
	bandSet := map[string]bool{}
	for _, target := range c.Targets {
		targets = append(targets, target.Name)
		bandSet[target.Band] = true
	}
	bands := make([]string, 0, len(bandSet))
	for band := range bandSet {
		bands = append(bands, band)
	}
	sort.Strings(targets)
	sort.Strings(bands)
	return Provenance{CampaignID: c.ID, Targets: targets, Bands: bands, Events: len(c.Events)}
}

func (p Provenance) Compact() string {
	return p.CampaignID + ":" + strings.Join(p.Targets, ",") + ":" + strings.Join(p.Bands, ",")
}
func (p Provenance) IncludesBand(band string) bool {
	needle := "," + band + ","
	haystack := "," + strings.Join(p.Bands, ",") + ","
	return strings.Contains(haystack, needle)
}
