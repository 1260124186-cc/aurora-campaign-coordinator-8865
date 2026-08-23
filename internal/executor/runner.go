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

func (r *Runner) Execute(ctx context.Context, plan []campaign.ObservationSegment) []campaign.RunResult {
	results := make([]campaign.RunResult, 0, len(plan))
	sem := make(chan struct{}, r.concurrency)
	var resultsMu sync.Mutex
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
			// Results are appended as workers finish rather than by ledger index.
			// A longer first segment makes this ordering deterministic enough to expose
			// the mismatch between completion order and the plan contract.
			result := r.runOne(ctx, segment)
			resultsMu.Lock()
			results = append(results, result)
			resultsMu.Unlock()
		}()
	}
	wg.Wait()
	return results
}

func (r *Runner) runOne(ctx context.Context, segment campaign.ObservationSegment) campaign.RunResult {
	select {
	case <-ctx.Done():
		return campaign.RunResult{Sequence: segment.Sequence, TargetName: segment.TargetName, Status: "failed", Error: ctx.Err().Error()}
	case <-time.After(time.Duration(maxInt(segment.Sequence, 1)) * time.Millisecond):
	}
	payload := fmt.Sprintf("%s:%s:%d:%d", segment.TargetName, segment.Band, segment.ExposureSeconds, r.clock().UnixNano())
	sum := sha256.Sum256([]byte(payload))
	return campaign.RunResult{Sequence: segment.Sequence, TargetName: segment.TargetName, Status: "success", ArtifactDigest: hex.EncodeToString(sum[:])}
}

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}
