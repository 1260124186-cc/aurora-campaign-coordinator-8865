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
	preparedMu  sync.RWMutex
	prepared    []campaign.ObservationSegment
}

func NewRunner(concurrency int) *Runner {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Runner{concurrency: concurrency, clock: time.Now}
}

func (r *Runner) Prepare(plan []campaign.ObservationSegment) {
	r.preparedMu.Lock()
	defer r.preparedMu.Unlock()
	r.prepared = append(r.prepared[:0], plan...)
}

func (r *Runner) preparedPlan() []campaign.ObservationSegment {
	r.preparedMu.RLock()
	defer r.preparedMu.RUnlock()
	return append([]campaign.ObservationSegment(nil), r.prepared...)
}

func (r *Runner) Execute(ctx context.Context, plan []campaign.ObservationSegment) []campaign.RunResult {
	if prepared := r.preparedPlan(); len(prepared) > 0 {
		plan = prepared
	}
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
