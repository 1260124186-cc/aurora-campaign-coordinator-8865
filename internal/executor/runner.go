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
	// Pre-allocate one slot per plan segment so every worker writes into the
	// position that matches its ledger index, regardless of completion order.
	// Distinct indices map to distinct backing-array elements, so concurrent
	// writes are safe; wg.Wait establishes the happens-before edge that makes
	// every slot readable on return.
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
