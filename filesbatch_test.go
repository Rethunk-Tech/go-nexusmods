package nexusmods

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Rethunk-Tech/go-httpkit"
)

func TestFilesOfAsksForEveryModInOneRequest(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body struct {
			Query string `json:"query"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if !strings.Contains(body.Query, "m41150: modFiles(modId: 41150") || !strings.Contains(body.Query, "m28261: modFiles(modId: 28261") {
			t.Errorf("query %q", body.Query)
		}
		_, _ = w.Write([]byte(`{"data":{"m41150":[{"fileId":185334,"name":"Quest Helper","version":"0.3.4","category":"MAIN","sizeInBytes":"12345"},{"fileId":185335,"name":"Old","version":"0.3.3","category":"OLD_VERSION","sizeInBytes":null}],"m28261":[]}}`))
	}))
	defer srv.Close()
	c := New("TestApp", "test").WithKey("k")
	c.BaseURL = srv.URL
	got, err := c.FilesOf(t.Context(), stardew, []int{41150, 28261})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || len(got[41150]) != 2 || got[41150][0].FileID != 185334 {
		t.Fatalf("calls %d files %+v", calls, got)
	}
	if got[41150][0].SizeBytes != 12345 || got[41150][1].SizeBytes != 0 {
		t.Fatalf("sizes %d and %d, want 12345 and 0 for null", got[41150][0].SizeBytes, got[41150][1].SizeBytes)
	}
}

func TestFilesOfStopsAtARateLimitWithoutRetrying(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	c := New("TestApp", "test").WithKey("k")
	c.BaseURL = srv.URL
	ids := make([]int, 120)
	for i := range ids {
		ids[i] = i + 1
	}
	var limit *httpkit.RateLimitError
	if _, err := c.FilesOf(t.Context(), stardew, ids); !errors.As(err, &limit) || calls != 1 {
		t.Fatalf("calls %d, err %v", calls, err)
	}
}

func TestFilesOfReturnsGraphQLErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"too complex"}]}`))
	}))
	defer srv.Close()
	c := New("TestApp", "test").WithKey("k")
	c.BaseURL = srv.URL
	got, err := c.FilesOf(t.Context(), stardew, []int{41150})
	if err == nil || !strings.Contains(err.Error(), "too complex") {
		t.Fatalf("err %v files %+v", err, got)
	}
}
