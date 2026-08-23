package executor

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"aurora-campaign-coordinator/internal/campaign"
)

// RecordedRun couples an execution result to successful journal persistence.
// A runner only exposes the embedded result after it was recorded.
type RecordedRun struct {
	run campaign.RunResult
}

func (r RecordedRun) Run() campaign.RunResult { return r.run }

type JournalEntry struct {
	At       time.Time `json:"at"`
	Sequence int       `json:"sequence"`
	Stage    string    `json:"stage"`
	Detail   string    `json:"detail"`
}

type Journal struct {
	mu        sync.RWMutex
	entries   []JournalEntry
	completed map[string]campaign.RunResult
}

func NewJournal() *Journal {
	return &Journal{entries: make([]JournalEntry, 0), completed: make(map[string]campaign.RunResult)}
}

func (j *Journal) Record(sequence int, stage, detail string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.entries = append(j.entries, JournalEntry{At: time.Now().UTC(), Sequence: sequence, Stage: stage, Detail: detail})
}

func (j *Journal) Replay(campaignID string, sequence int) (RecordedRun, bool) {
	j.mu.RLock()
	defer j.mu.RUnlock()
	result, ok := j.completed[journalKey(campaignID, sequence)]
	return RecordedRun{run: result}, ok
}

func (j *Journal) Remember(campaignID string, result campaign.RunResult) RecordedRun {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.completed[journalKey(campaignID, result.Sequence)] = result
	return RecordedRun{run: result}
}

func (j *Journal) Entries() []JournalEntry {
	j.mu.RLock()
	defer j.mu.RUnlock()
	result := append([]JournalEntry(nil), j.entries...)
	sort.SliceStable(result, func(i, k int) bool { return result[i].At.Before(result[k].At) })
	return result
}

func (j *Journal) Count(stage string) int {
	j.mu.RLock()
	defer j.mu.RUnlock()
	count := 0
	for _, entry := range j.entries {
		if entry.Stage == stage {
			count++
		}
	}
	return count
}

func (j *Journal) Last(sequence int) (JournalEntry, bool) {
	j.mu.RLock()
	defer j.mu.RUnlock()
	for index := len(j.entries) - 1; index >= 0; index-- {
		if j.entries[index].Sequence == sequence {
			return j.entries[index], true
		}
	}
	return JournalEntry{}, false
}

func journalKey(campaignID string, sequence int) string {
	return fmt.Sprintf("%s:segment-%d", campaignID, sequence)
}
