package service

import (
	"sync"
	"time"
	"testing"

	"aurora-campaign-coordinator/internal/campaign"
)

func TestConcurrentSealDoesNotPublishFailedArtifact(t *testing.T) {
	t.Parallel()
	for attempt := 0; attempt < 20; attempt++ {
		svc := New(campaign.NewRepository())
		c, err := svc.DemoCompile()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.Execute(c.ID); err != nil {
			t.Fatal(err)
		}

		start := make(chan struct{})
		results := make(chan struct {
			artifactDigest  string
			artifactCreated time.Time
			err             error
		}, 2)
		var wg sync.WaitGroup
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, artifact, sealErr := svc.Seal(c.ID)
					results <- struct {
					artifactDigest  string
					artifactCreated time.Time
					err             error
				}{artifact.Digest, artifact.CreatedAt, sealErr}
			}()
		}
		close(start)
		wg.Wait()
		close(results)

		var successful string
		var successfulCreated time.Time
		successes, failures := 0, 0
		for result := range results {
			if result.err == nil {
				successes++
				successful = result.artifactDigest
				successfulCreated = result.artifactCreated
			} else {
				failures++
			}
		}
		if successes != 1 || failures != 1 {
			t.Fatalf("seal outcomes = %d successes, %d failures", successes, failures)
		}
		entry, ok := svc.archiveIndex.Get(c.ID)
		if !ok {
			t.Fatal("successful seal was not indexed")
		}
		if entry.Digest != successful {
			t.Fatalf("archive index points at digest %s from failed seal, successful digest was %s", entry.Digest, successful)
		}
		// The digest is not sufficient to identify the winning artifact: two
		// concurrent builds may legitimately hash the same logical payload.
		// The index must also point at the artifact returned by the successful
		// state transition, not merely at an equivalent failed build.
		// Compare the complete publication identity exposed by the service.
		if !entry.CreatedAt.Equal(successfulCreated) {
			t.Fatalf("archive index points at artifact created at %s from failed seal, successful artifact was created at %s", entry.CreatedAt, successfulCreated)
		}
	}
}

func TestArchiveIndexStartsEmpty(t *testing.T) {
	t.Parallel()
	svc := New(campaign.NewRepository())
	if _, ok := svc.archiveIndex.Get("missing"); ok {
		t.Fatal("new archive index unexpectedly contained an entry")
	}
}
