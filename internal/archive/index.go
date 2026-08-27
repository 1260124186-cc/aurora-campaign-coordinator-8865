package archive

import (
	"sort"
	"sync"
	"time"
)

type IndexEntry struct {
	Label     string    `json:"label"`
	Digest    string    `json:"digest"`
	CreatedAt time.Time `json:"created_at"`
}

type Index struct {
	mu      sync.RWMutex
	entries map[string]IndexEntry
}

func NewIndex() *Index { return &Index{entries: make(map[string]IndexEntry)} }

func (i *Index) Add(artifact Artifact) IndexEntry {
	entry := IndexEntry{Label: ArchiveLabel(artifact), Digest: artifact.Digest, CreatedAt: artifact.CreatedAt}
	i.mu.Lock()
	defer i.mu.Unlock()
	// Archive identity is campaign-scoped. Keying by campaign id keeps a
	// concurrent or retried seal idempotent: repeated successful seals for the
	// same campaign overwrite the single retained entry instead of leaving
	// additional retained resources behind.
	i.entries[artifact.CampaignID] = entry
	return entry
}

func (i *Index) Get(campaignID string) (IndexEntry, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	entry, ok := i.entries[campaignID]
	return entry, ok
}

func (i *Index) List() []IndexEntry {
	i.mu.RLock()
	defer i.mu.RUnlock()
	entries := make([]IndexEntry, 0, len(i.entries))
	for _, entry := range i.entries {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(a, b int) bool { return entries[a].CreatedAt.Before(entries[b].CreatedAt) })
	return entries
}

func (i *Index) Count() int { i.mu.RLock(); defer i.mu.RUnlock(); return len(i.entries) }
