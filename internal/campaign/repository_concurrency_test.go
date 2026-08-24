package campaign

import (
	"sync"
	"testing"
	"time"
)

func testTarget(name string) Target {
	return Target{Name: name, RightAscension: 10, Declination: 20, Priority: 1, ExposureSeconds: 30, Band: "g"}
}

func TestConcurrentUpdatesDoNotDropTargets(t *testing.T) {
	repo := NewRepository()
	created := repo.Create("night run")
	ready := make(chan struct{}, 2)
	release := make(chan struct{})
	var wg sync.WaitGroup
	for _, name := range []string{"vega", "sirius"} {
		name := name
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repo.Update(created.ID, func(c *Campaign) error {
				ready <- struct{}{}
				<-release
				return c.AddTarget(testTarget(name))
			})
			if err != nil {
				t.Errorf("update %s failed: %v", name, err)
			}
		}()
	}

	select {
	case <-ready:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("first update did not enter callback")
	}
	select {
	case <-ready:
	case <-time.After(200 * time.Millisecond):
	}
	close(release)
	wg.Wait()

	final, ok := repo.Get(created.ID)
	if !ok {
		t.Fatal("campaign disappeared")
	}
	if len(final.Targets) != 2 {
		t.Fatalf("concurrent updates dropped a target: got %#v", final.Targets)
	}
}

func TestSequentialUpdatesPreserveTargets(t *testing.T) {
	repo := NewRepository()
	created := repo.Create("night run")
	for _, name := range []string{"vega", "sirius"} {
		if _, err := repo.Update(created.ID, func(c *Campaign) error {
			return c.AddTarget(testTarget(name))
		}); err != nil {
			t.Fatal(err)
		}
	}
	final, _ := repo.Get(created.ID)
	if len(final.Targets) != 2 || final.Version != 3 {
		t.Fatalf("sequential updates changed repository contract: %#v", final)
	}
}
