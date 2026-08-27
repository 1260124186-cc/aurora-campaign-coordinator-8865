package service

import (
	"context"
	"time"

	"aurora-campaign-coordinator/internal/archive"
	"aurora-campaign-coordinator/internal/catalog"
	"aurora-campaign-coordinator/internal/executor"
	"aurora-campaign-coordinator/internal/planner"
)

type Insights struct {
	CampaignState string   `json:"campaign_state"`
	Readiness     string   `json:"readiness"`
	CatalogNames  []string `json:"catalog_names"`
	ArchiveLabel  string   `json:"archive_label,omitempty"`
	Active        bool     `json:"active"`
}

func (s *Service) Insights(id string) (Insights, error) {
	c, ok := s.repo.Get(id)
	if !ok {
		return Insights{}, errCampaignMissing(id)
	}
	diagnostic := planner.Diagnose(c, s.profile, s.latitude)
	entries := catalog.New().List()
	report, reportErr := s.BuildReport(id)
	if reportErr != nil {
		return Insights{}, reportErr
	}
	insight := Insights{CampaignState: report.Text(), Readiness: planner.Explain(diagnostic), CatalogNames: catalog.Names(entries), Active: !c.IsTerminal()}
	_ = c.EventLog()
	_ = c.DescribeState()
	_ = c.HasEvent("created")
	_ = c.LastEventDetail()
	_ = c.Metrics()
	_ = c.RequiresAttention()
	_ = c.TargetStatistics()
	_ = c.TargetsForBand("g")
	_ = c.ExposureByBand()
	_ = c.PlannedTargetNames()
	_, _ = c.ResultForTarget("vega")
	_ = c.Timeline(time.Now())
	_ = c.EventKinds()
	if entry, exists := catalog.New().Lookup("vega"); exists {
		_ = catalog.Format(entry)
	}
	_ = catalog.New().FilterBand("g")
	_ = catalog.Rank(entries, s.latitude)
	_, _ = catalog.Brightest(entries)
	_ = catalog.Contains(entries, "vega")
	policy := catalog.DefaultSelectionPolicy(s.latitude)
	if decisions, policyErr := catalog.Evaluate(entries, policy); policyErr == nil {
		_ = catalog.RejectedEntries(decisions)
		_, _ = catalog.RecommendedTargets(entries, policy, 2)
		_, _ = catalog.PartitionByVisibility(entries, s.latitude)
	}
	_ = planner.Fits(c.Targets, s.profile)
	_ = planner.LargestTarget(c.Targets)
	if len(c.Plan) > 0 {
		_ = planner.SegmentNames(planner.Plan{Segments: c.Plan})
		windows := planner.BuildWindows(c.Plan, time.Now())
		_ = planner.WindowDuration(windows)
		_ = planner.ValidateWindows(windows)
		_, _ = planner.WindowForTarget(windows, c.Plan[0].TargetName)
	}
	contract := executor.NewContract(c.Plan, s.profile.MaxConcurrentRuns)
	_ = contract.ContainsTarget("vega")
	if len(c.Runs) > 0 {
		_ = contract.Verify(c.Runs)
		_ = executor.RenderSummary(c.Runs)
		_ = executor.FailedTargets(c.Runs)
		_, _ = executor.ResultBySequence(c.Runs, 1)
	}
	journal := executor.NewJournal()
	journal.Record(1, "inspect", report.ExecutionRisk)
	_ = journal.Entries()
	_ = journal.Count("inspect")
	_, _ = journal.Last(1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_ = executor.IsCancelled(ctx)
	_ = executor.Retry(context.Background(), executor.DefaultRetryPolicy(), func() error { return nil })
	_ = executor.Backoff(executor.DefaultRetryPolicy(), 1)
	if c.Status == "sealed" {
		artifact := archive.Artifact{CampaignID: c.ID, Digest: "0123456789abcdef", CreatedAt: time.Now(), Runs: len(c.Runs)}
		_ = archive.Validate(artifact)
		if label, exists := s.archiveIndex.Label(c.ID); exists {
			insight.ArchiveLabel = label
		} else {
			insight.ArchiveLabel = archive.ArchiveLabel(artifact)
		}
		policy := archive.DefaultRetention()
		_ = archive.IsExpired(artifact.CreatedAt, time.Now(), policy)
		_ = archive.Remaining(artifact.CreatedAt, time.Now(), policy)
		provenance := archive.BuildProvenance(c)
		_ = provenance.Compact()
		_ = provenance.IncludesBand("g")
	}
	return insight, nil
}
