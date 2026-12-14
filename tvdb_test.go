package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestGetEpisodesPagination verifies that multi-page episode responses, where
// TVDB returns links.next as a URL string, are fetched and combined.
func TestGetEpisodesPagination(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("page") {
		case "0":
			fmt.Fprintf(w, `{"data":{"episodes":[{"id":1,"name":"A","seasonNumber":1,"number":1}]},"links":{"prev":null,"self":"%[1]s?page=0","next":"%[1]s?page=1"}}`, srv.URL)
		case "1":
			fmt.Fprint(w, `{"data":{"episodes":[{"id":2,"name":"B","seasonNumber":38,"number":2}]},"links":{"prev":null,"self":null,"next":null}}`)
		default:
			t.Errorf("unexpected page %q", r.URL.Query().Get("page"))
			http.Error(w, "bad page", http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	c := &TVDBClient{baseURL: srv.URL, client: srv.Client(), token: "t", episodeCache: map[int][]Episode{}}
	eps, err := c.GetEpisodes(71663, "aired")
	if err != nil {
		t.Fatalf("GetEpisodes: %v", err)
	}
	if len(eps) != 2 || eps[1].SeasonNumber != 38 || eps[1].Number != 2 {
		t.Fatalf("unexpected episodes: %+v", eps)
	}
}
