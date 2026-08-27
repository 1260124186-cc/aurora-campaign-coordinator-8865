package httpapi

import (
	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/service"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	h := New(service.New(campaign.NewRepository())).Handler()
	r := httptest.NewRecorder()
	q := httptest.NewRequest("GET", "/health", nil)
	h.ServeHTTP(r, q)
	if r.Code != 200 {
		t.Fatal(r.Code)
	}
}
