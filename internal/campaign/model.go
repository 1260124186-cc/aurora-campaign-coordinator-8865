package campaign

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Status string

const (
	Draft     Status = "draft"
	Compiled  Status = "compiled"
	Running   Status = "running"
	Completed Status = "completed"
	Sealed    Status = "sealed"
)

type Target struct {
	Name            string  `json:"name"`
	RightAscension  float64 `json:"right_ascension"`
	Declination     float64 `json:"declination"`
	Priority        int     `json:"priority"`
	ExposureSeconds int     `json:"exposure_seconds"`
	Band            string  `json:"band"`
}

type ObservationSegment struct {
	Sequence        int    `json:"sequence"`
	TargetName      string `json:"target_name"`
	Band            string `json:"band"`
	ExposureSeconds int    `json:"exposure_seconds"`
}

type Campaign struct {
	ID        string               `json:"id"`
	Title     string               `json:"title"`
	Status    Status               `json:"status"`
	Targets   []Target             `json:"targets"`
	Plan      []ObservationSegment `json:"plan"`
	Runs      []RunResult          `json:"runs"`
	Events    []Event              `json:"events"`
	CreatedAt time.Time            `json:"created_at"`
	UpdatedAt time.Time            `json:"updated_at"`
	Version   int64                `json:"version"`
}

type RunResult struct {
	Sequence       int    `json:"sequence"`
	TargetName     string `json:"target_name"`
	Status         string `json:"status"`
	ArtifactDigest string `json:"artifact_digest"`
	Error          string `json:"error,omitempty"`
}

type Event struct {
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"`
	Detail string    `json:"detail"`
}

type Repository struct {
	mu        sync.RWMutex
	campaigns map[string]*Campaign
	nextID    int64
}

func NewRepository() *Repository { return &Repository{campaigns: make(map[string]*Campaign)} }
func (r *Repository) Create(title string) *Campaign {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	now := time.Now().UTC()
	c := &Campaign{ID: fmt.Sprintf("cmp-%04d", r.nextID), Title: strings.TrimSpace(title), Status: Draft, CreatedAt: now, UpdatedAt: now, Version: 1}
	c.addEvent("created", "draft campaign created")
	r.campaigns[c.ID] = c
	return cloneCampaign(c)
}
func (r *Repository) Get(id string) (*Campaign, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.campaigns[id]
	if !ok {
		return nil, false
	}
	return cloneCampaign(c), true
}
func (r *Repository) Update(id string, fn func(*Campaign) error) (*Campaign, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.campaigns[id]
	if !ok {
		return nil, fmt.Errorf("campaign %s not found", id)
	}
	if err := fn(c); err != nil {
		return nil, err
	}
	c.UpdatedAt = time.Now().UTC()
	c.Version++
	return cloneCampaign(c), nil
}
func (c *Campaign) addEvent(kind, detail string) {
	c.Events = append(c.Events, Event{At: time.Now().UTC(), Kind: kind, Detail: detail})
}
func (c *Campaign) transition(next Status) error {
	valid := map[Status]map[Status]bool{Draft: {Compiled: true}, Compiled: {Running: true}, Running: {Completed: true}, Completed: {Sealed: true}}
	if !valid[c.Status][next] {
		return fmt.Errorf("invalid transition %s -> %s", c.Status, next)
	}
	c.Status = next
	c.addEvent("status", string(next))
	return nil
}
func (c *Campaign) AddTarget(t Target) error {
	if strings.TrimSpace(t.Name) == "" {
		return errors.New("target name is required")
	}
	if t.RightAscension < 0 || t.RightAscension >= 360 {
		return errors.New("right ascension must be in [0,360)")
	}
	if t.Declination < -90 || t.Declination > 90 {
		return errors.New("declination must be in [-90,90]")
	}
	if t.Priority < 1 || t.Priority > 5 {
		return errors.New("priority must be between 1 and 5")
	}
	if t.ExposureSeconds < 1 || t.ExposureSeconds > 3600 {
		return errors.New("exposure must be between 1 and 3600 seconds")
	}
	if t.Band == "" {
		return errors.New("band is required")
	}
	for _, existing := range c.Targets {
		if strings.EqualFold(existing.Name, t.Name) {
			return errors.New("target already exists")
		}
	}
	if c.Status != Draft {
		return errors.New("targets can only be added to draft campaigns")
	}
	c.Targets = append(c.Targets, t)
	c.addEvent("target-added", t.Name)
	return nil
}
func (c *Campaign) SetPlan(plan []ObservationSegment) error {
	if c.Status != Draft {
		return errors.New("plan can only be compiled from draft")
	}
	c.Plan = append([]ObservationSegment(nil), plan...)
	return c.transition(Compiled)
}
func (c *Campaign) BeginExecution() error {
	if len(c.Plan) == 0 {
		return errors.New("campaign has no execution plan")
	}
	if c.Status == Running {
		// Allow idempotent re-execution so a previously failed run can be
		// retried without leaving the campaign stuck in an unreachable state.
		return nil
	}
	return c.transition(Running)
}
func (c *Campaign) FinishExecution(results []RunResult) error {
	if c.Status != Running {
		return errors.New("campaign is not running")
	}
	if len(results) != len(c.Plan) {
		return errors.New("run result count does not match plan")
	}
	c.Runs = append([]RunResult(nil), results...)
	if !allRunResultsSucceeded(results) {
		// A failed observation segment must propagate to the activity state.
		// The campaign stays in Running so the archive boundary can reject it
		// and a retry can re-execute the plan.
		c.addEvent("execution", "failed run results recorded")
		return fmt.Errorf("execution produced %d failed run(s)", countFailedRunResults(results))
	}
	if err := c.transition(Completed); err != nil {
		return err
	}
	return nil
}
func (c *Campaign) Seal() error {
	if len(c.Runs) != len(c.Plan) {
		return errors.New("campaign has incomplete runs")
	}
	if !allRunResultsSucceeded(c.Runs) {
		return errors.New("campaign has failed runs and cannot be sealed")
	}
	return c.transition(Sealed)
}

func allRunResultsSucceeded(results []RunResult) bool {
	if len(results) == 0 {
		return false
	}
	for _, result := range results {
		if result.Status != "success" {
			return false
		}
	}
	return true
}

func countFailedRunResults(results []RunResult) int {
	count := 0
	for _, result := range results {
		if result.Status != "success" {
			count++
		}
	}
	return count
}

func cloneCampaign(src *Campaign) *Campaign {
	dst := *src
	dst.Targets = append([]Target(nil), src.Targets...)
	dst.Plan = append([]ObservationSegment(nil), src.Plan...)
	dst.Runs = append([]RunResult(nil), src.Runs...)
	dst.Events = append([]Event(nil), src.Events...)
	return &dst
}
