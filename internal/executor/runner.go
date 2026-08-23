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
	journal     *Journal
}

func NewRunner(concurrency int) *Runner {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Runner{concurrency: concurrency, clock: time.Now, journal: NewJournal()}
}

func (r *Runner) Execute(ctx context.Context, campaignID string, plan []campaign.ObservationSegment) []campaign.RunResult {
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
			results[index] = r.runOne(ctx, campaignID, segment).Run()
		}()
	}
	wg.Wait()
	return results
}

func (r *Runner) runOne(ctx context.Context, campaignID string, segment campaign.ObservationSegment) RecordedRun {
	if replayed, ok := r.journal.Replay(campaignID, segment.Sequence); ok {
		return replayed
	}
	select {
	case <-ctx.Done():
		return RecordedRun{run: campaign.RunResult{Sequence: segment.Sequence, TargetName: segment.TargetName, Status: "failed", Error: ctx.Err().Error()}}
	case <-time.After(time.Millisecond):
	}
	payload := fmt.Sprintf("%s:%s:%d:%d", segment.TargetName, segment.Band, segment.ExposureSeconds, r.clock().UnixNano())
	sum := sha256.Sum256([]byte(payload))
	result := campaign.RunResult{Sequence: segment.Sequence, TargetName: segment.TargetName, Status: "success", ArtifactDigest: hex.EncodeToString(sum[:])}
	return r.journal.Remember(campaignID, result)
}
