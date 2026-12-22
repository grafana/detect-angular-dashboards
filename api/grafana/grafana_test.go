package grafana

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/grafana/detect-angular-dashboards/api"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetDashboardsRequestsOnlyDashboards(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.URL.Query().Get("type"); got != "dash-db" {
			t.Errorf("search type = %q, want dash-db", got)
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Errorf("search page = %q, want 2", got)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`[{"uid":"dashboard"}]`)), Header: make(http.Header)}, nil
	})}
	cl := NewAPIClient(api.NewClient("http://grafana/api", api.WithHTTPClient(client)))
	got, err := cl.GetDashboards(context.Background(), 2)
	if err != nil || len(got) != 1 || got[0].UID != "dashboard" {
		t.Fatalf("GetDashboards = %v, %v; want dashboard, nil", got, err)
	}
}
