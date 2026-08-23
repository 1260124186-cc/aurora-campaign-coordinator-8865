package executor

import (
	"fmt"
	"sort"

	"aurora-campaign-coordinator/internal/campaign"
)

type Contract struct {
	ExpectedSegments int      `json:"expected_segments"`
	TargetNames      []string `json:"target_names"`
	Sequences        []int    `json:"sequences"`
	ConcurrentLimit  int      `json:"concurrent_limit"`
}

func NewContract(plan []campaign.ObservationSegment, concurrentLimit int) Contract {
	names := make([]string, 0, len(plan))
	sequences := make([]int, 0, len(plan))
	for _, segment := range plan {
		names = append(names, segment.TargetName)
		sequences = append(sequences, segment.Sequence)
	}
	// Preserve night-plan order instead of sorting alphabetically: the ledger
	// returned by the runner must line up with the plan position-for-position.
	return Contract{ExpectedSegments: len(plan), TargetNames: names, Sequences: sequences, ConcurrentLimit: concurrentLimit}
}

func (c Contract) Verify(results []campaign.RunResult) error {
	if len(results) != c.ExpectedSegments {
		return fmt.Errorf("expected %d results, got %d", c.ExpectedSegments, len(results))
	}
	for index, target := range c.TargetNames {
		if results[index].TargetName != target {
			return fmt.Errorf("result %d belongs to %s, expected %s", index, results[index].TargetName, target)
		}
		if results[index].Sequence != c.Sequences[index] {
			return fmt.Errorf("result %d has sequence %d, expected %d", index, results[index].Sequence, c.Sequences[index])
		}
	}
	return nil
}

func (c Contract) ContainsTarget(name string) bool {
	names := append([]string(nil), c.TargetNames...)
	sort.Strings(names)
	position := sort.SearchStrings(names, name)
	return position < len(names) && names[position] == name
}
