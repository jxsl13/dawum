package dawum

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

type getDataRoundTripper func(*http.Request) (*http.Response, error)

func (f getDataRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestGetDataUsesProvidedClient(t *testing.T) {
	// Keep the test offline even if GetData regresses to the default client.
	defaultClient := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = defaultClient })
	http.DefaultClient = &http.Client{Transport: getDataRoundTripper(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("unexpected default-client request")
	})}

	want := errors.New("custom transport")
	client := &http.Client{Transport: getDataRoundTripper(func(*http.Request) (*http.Response, error) {
		return nil, want
	})}

	if _, err := GetData(context.Background(), WithClient(client)); !errors.Is(err, want) {
		t.Fatalf("GetData error = %v, want custom transport error", err)
	}
}
