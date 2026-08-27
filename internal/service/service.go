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
	return s.ExecuteContext(context.Background(), id)
}

// ExecuteContext runs one campaign while retaining the caller's cancellation lifecycle.
func (s *Service) ExecuteContext(parent context.Context, id string) (*campaign.Campaign, error) {
	c, ok := s.repo.Get(id)
	if !ok {
		return nil, fmt.Errorf("campaign %s not found", id)
	}
	if parent == nil {
		parent = context.Background()
	}
	if _, err := s.repo.Update(id, func(current *campaign.Campaign) error { return current.BeginExecution() }); err != nil {
		return nil, err
	}
	// Derive the execution deadline from the caller's context so that a client
	// disconnect cancels the in-flight run instead of letting it report success.
	ctx, cancel := executor.WithExecutionDeadline(parent, 20)
	defer cancel()
	results := s.runner.Execute(ctx, c.Plan)
	if err := ctx.Err(); err != nil {
		_, _ = s.repo.Update(id, func(current *campaign.Campaign) error {
			return current.RecordExecutionCancellation(err)
		})
		return nil, err
	}
	return s.repo.Update(id, func(current *campaign.Campaign) error { return current.FinishExecution(results) })
}
func (s *Service) Seal(id string) (*campaign.Campaign, archive.Artifact, error) {
	c, ok := s.repo.Get(id)
	if !ok {
		return nil, archive.Artifact{}, fmt.Errorf("campaign %s not found", id)
	}
	if err := archive.CanSeal(c); err != nil {
		return nil, archive.Artifact{}, err
	}
	summary := executor.Summarize(c.Runs)
	artifact, err := archive.Build(c, summary)
	if err != nil {
		return nil, archive.Artifact{}, err
	}
	updated, err := s.repo.Update(id, func(current *campaign.Campaign) error { return current.Seal() })
	if err == nil {
		s.archiveIndex.Add(artifact)
	}
	return updated, artifact, err
}
func (s *Service) Get(id string) (*campaign.Campaign, bool) { return s.repo.Get(id) }
func (s *Service) Profile() campaign.InstrumentProfile      { return s.profile }
