package executor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"aurora-campaign-coordinator/internal/campaign"
)

type Runner struct {
	concurrency int
	clock       func() time.Time
}

func NewRunner(concurrency int) *Runner {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Runner{concurrency: concurrency, clock: time.Now}
}

// Prepare is retained for callers that stage a plan ahead of execution, but it
// intentionally holds no state. Prior versions cached the prepared plan across
// invocations, which allowed one campaign's plan to leak into a later
// campaign's execution. Each Execute now runs only the plan it is given.
func (r *Runner) Prepare(_ []campaign.ObservationSegment) {}

func (r *Runner) Execute(ctx context.Context, plan []campaign.ObservationSegment) []campaign.RunResult {
	results := make([]campaign.RunResult, len(plan))
	sem := make(chan struct{}, r.concurrency)
	var wg sync.WaitGroup
	for index, segment := range plan {
		index, segment := index, segment
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				results[index] = campaign.RunResult{Sequence: segment.Sequence, TargetName: segment.TargetName, Status: "failed", Error: ctx.Err().Error()}
				return
			}
			defer func() { <-sem }()
			results[index] = r.runOne(ctx, segment)
		}()
	}
	wg.Wait()
	return results
}

func (r *Runner) runOne(ctx context.Context, segment campaign.ObservationSegment) campaign.RunResult {
	select {
	case <-ctx.Done():
		return campaign.RunResult{Sequence: segment.Sequence, TargetName: segment.TargetName, Status: "failed", Error: ctx.Err().Error()}
	case <-time.After(time.Millisecond):
	}
	payload := fmt.Sprintf("%s:%s:%d:%d", segment.TargetName, segment.Band, segment.ExposureSeconds, r.clock().UnixNano())
	sum := sha256.Sum256([]byte(payload))
	return campaign.RunResult{Sequence: segment.Sequence, TargetName: segment.TargetName, Status: "success", ArtifactDigest: hex.EncodeToString(sum[:])}
}
