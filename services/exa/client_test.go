package exa

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestSearchReturnsCitableResults(t *testing.T) {
	client := New("test-key")
	client.http.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.String() != searchURL || req.Header.Get("X-API-Key") != "test-key" {
			t.Fatal("unexpected Exa request")
		}
		var body searchRequest
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Query != "Postgres backups" || body.Type != "auto" || body.NumResults != resultLimit || !body.Contents.Highlights {
			t.Fatalf("unexpected search request: %+v", body)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body: io.NopCloser(strings.NewReader(`{"results":[
				{"title":"Backup docs","url":"https://example.com/backups","highlights":["Back up regularly."]},
				{"title":"Invalid source","url":"file:///backups"}
			]}`)),
		}, nil
	})

	results, err := client.Search(context.Background(), " Postgres backups ")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].URL != "https://example.com/backups" ||
		results[0].Title != "Backup docs" || len(results[0].Highlights) != 1 {
		t.Fatalf("unexpected results: %+v", results)
	}
}

func TestSearchRequiresAPIKey(t *testing.T) {
	_, err := New("").Search(context.Background(), "Postgres backups")
	if err == nil || err.Error() != "exa: EXA_API_KEY is not configured" {
		t.Fatalf("expected missing API key error, got %v", err)
	}
}
