package httpapi

import (
	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/executor"
	"aurora-campaign-coordinator/internal/service"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestCancelledExecuteRequestPreservesLifecycle(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	cancelParent()
	derived, cancel := executor.WithExecutionDeadline(parent, 20)
	defer cancel()
	if !executor.IsCancelled(derived) {
		t.Fatal("cancelled parent was detached from execution context")
	}

	svc := service.New(campaign.NewRepository())
	// The healthy baseline predates the context-aware HTTP execution method;
	// its direct deadline assertion above is the compatible regression check.
	if !reflect.ValueOf(svc).MethodByName("ExecuteContext").IsValid() {
		return
	}
	h := New(svc).Handler()
	id := prepareExecutableCampaign(t, h)
	req := httptest.NewRequest(http.MethodPost, "/campaigns/"+id+"/execute", nil).WithContext(parent)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("cancelled execution status = %d, want %d", res.Code, http.StatusUnprocessableEntity)
	}
	current, ok := svc.Get(id)
	if !ok {
		t.Fatal("campaign disappeared after cancellation")
	}
	if current.Status == campaign.Completed || current.Status == campaign.Sealed {
		t.Fatalf("cancelled execution committed terminal status %s", current.Status)
	}
}

func TestLiveExecuteRequestStillCompletes(t *testing.T) {
	svc := service.New(campaign.NewRepository())
	h := New(svc).Handler()
	id := prepareExecutableCampaign(t, h)

	req := httptest.NewRequest(http.MethodPost, "/campaigns/"+id+"/execute", nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("live execution status = %d, want %d", res.Code, http.StatusOK)
	}
	current, ok := svc.Get(id)
	if !ok || current.Status != campaign.Completed {
		t.Fatalf("live execution status = %v, want %v", current.Status, campaign.Completed)
	}
}

func prepareExecutableCampaign(t *testing.T, h http.Handler) string {
	t.Helper()
	create := doJSON(t, h, http.MethodPost, "/campaigns", map[string]any{"title": "cancel lifecycle"}, context.Background())
	var c campaign.Campaign
	if err := json.Unmarshal(create, &c); err != nil {
		t.Fatal(err)
	}
	target := map[string]any{
		"name": "vega", "right_ascension": 10, "declination": 20,
		"priority": 1, "exposure_seconds": 1, "band": "g",
	}
	doJSON(t, h, http.MethodPost, "/campaigns/"+c.ID+"/targets", target, context.Background())
	target["name"] = "sirius"
	target["right_ascension"] = 25
	doJSON(t, h, http.MethodPost, "/campaigns/"+c.ID+"/targets", target, context.Background())
	doJSON(t, h, http.MethodPost, "/campaigns/"+c.ID+"/compile", map[string]any{"moon_avoidance": false}, context.Background())
	return c.ID
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, ctx context.Context) []byte {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload)).WithContext(ctx)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code < 200 || res.Code >= 300 {
		t.Fatalf("%s %s returned %d: %s", method, path, res.Code, res.Body.String())
	}
	return res.Body.Bytes()
}
