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
				results[index] = cancelledResult(segment, ctx.Err())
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
		return cancelledResult(segment, ctx.Err())
	case <-time.After(time.Millisecond):
	}
	if err := ctx.Err(); err != nil {
		return cancelledResult(segment, err)
	}
	payload := fmt.Sprintf("%s:%s:%d:%d", segment.TargetName, segment.Band, segment.ExposureSeconds, r.clock().UnixNano())
	sum := sha256.Sum256([]byte(payload))
	return campaign.RunResult{Sequence: segment.Sequence, TargetName: segment.TargetName, Status: "success", ArtifactDigest: hex.EncodeToString(sum[:])}
}

func cancelledResult(segment campaign.ObservationSegment, err error) campaign.RunResult {
	message := "execution cancelled"
	if err != nil {
		message = err.Error()
	}
	return campaign.RunResult{
		Sequence: segment.Sequence, TargetName: segment.TargetName,
		Status: "failed", Error: message,
	}
}
