package service

import (
	"aurora-campaign-coordinator/internal/archive"
	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/catalog"
	"aurora-campaign-coordinator/internal/executor"
	"aurora-campaign-coordinator/internal/planner"
	"context"
	"fmt"
)

type Service struct {
	repo         *campaign.Repository
	profile      campaign.InstrumentProfile
	runner       *executor.Runner
	latitude     float64
	catalog      *catalog.Catalog
	archiveIndex *archive.Index
}

func New(repo *campaign.Repository) *Service {
	profile := campaign.DefaultProfile()
	return &Service{repo: repo, profile: profile, runner: executor.NewRunner(profile.MaxConcurrentRuns), latitude: 35.68, catalog: catalog.New(), archiveIndex: archive.NewIndex()}
}
func (s *Service) Create(title string) (*campaign.Campaign, error) {
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	return s.repo.Create(title), nil
}
func (s *Service) AddTarget(id string, t campaign.Target) (*campaign.Campaign, error) {
	return s.repo.Update(id, func(c *campaign.Campaign) error { return c.AddTarget(t) })
}
func (s *Service) Compile(id string, moonAvoidance bool) (*campaign.Campaign, error) {
	c, ok := s.repo.Get(id)
	if !ok {
		return nil, fmt.Errorf("campaign %s not found", id)
	}
	plan, err := planner.Compile(c, planner.Request{Profile: s.profile, Latitude: s.latitude, MoonAvoidance: moonAvoidance})
	if err != nil {
		return nil, err
	}
	return s.repo.Update(id, func(current *campaign.Campaign) error { return current.SetPlan(planner.ToCampaignPlan(plan)) })
}
func (s *Service) Execute(id string) (*campaign.Campaign, error) {
	c, ok := s.repo.Get(id)
	if !ok {
		return nil, errCampaignMissing(id)
	}
	if _, err := s.repo.Update(id, func(current *campaign.Campaign) error { return current.BeginExecution() }); err != nil {
		return nil, err
	}
	ctx, cancel := executor.WithExecutionDeadline(context.Background(), 20)
	defer cancel()
	results := s.runner.Execute(ctx, c.Plan)
	updated, err := s.repo.Update(id, func(current *campaign.Campaign) error { return current.FinishExecution(results) })
	if err != nil {
		// The execution failed but the run results were recorded on the
		// campaign. The state stays out of Completed so sealing is blocked and
		// a retry can re-execute the plan.
		return nil, err
	}
	return updated, nil
}
func (s *Service) Seal(id string) (*campaign.Campaign, archive.Artifact, error) {
	c, ok := s.repo.Get(id)
	if !ok {
		return nil, archive.Artifact{}, errCampaignMissing(id)
	}
	if err := archive.CanSeal(c); err != nil {
		// A failed or incomplete execution must surface as a business error at
		// the archive boundary; the campaign does not enter sealed.
		return nil, archive.Artifact{}, err
	}
	summary := executor.Summarize(c.Runs)
	artifact, err := archive.Build(c, summary)
	if err != nil {
		return nil, archive.Artifact{}, err
	}
	// Commit the sealed state before publishing any archive resource. If the
	// transition fails (e.g. a concurrent seal already completed it) no index
	// entry is added, so a failed retry cannot leave additional archivable
	// resources behind.
	updated, err := s.repo.Update(id, func(current *campaign.Campaign) error { return current.Seal() })
	if err != nil {
		return nil, archive.Artifact{}, err
	}
	s.archiveIndex.Add(artifact)
	return updated, artifact, nil
}
func (s *Service) Get(id string) (*campaign.Campaign, bool) { return s.repo.Get(id) }
func (s *Service) Profile() campaign.InstrumentProfile      { return s.profile }
