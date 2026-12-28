package web

import (
	"io"
	"net/http"
	"testing"
)

func getHostings(t *testing.T, server testServer, etag string) (status int, newETag, body string) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.url+"/hostings", nil)
	if err != nil {
		t.Fatal(err)
	}
	if etag != "" {
		request.Header.Set("If-None-Match", etag)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, response.Header.Get("ETag"), string(data)
}

func TestEmptyHostingsIsAnEmptyList(t *testing.T) {
	_, _, body := getHostings(t, startServer(t), "")
	if want := `{"version":1,"rooms":[]}`; body != want {
		t.Errorf("respondeu %s, esperava %s", body, want)
	}
}

func TestHostingsIsSentAgainOnlyWhenChanged(t *testing.T) {
	server := startServer(t)
	openRoom(t, server, createRoom)

	_, etag, _ := getHostings(t, server, "")
	// Um intermediário que comprime a resposta enfraquece o ETag com o W/.
	for _, same := range []string{etag, "W/" + etag} {
		if status, _, body := getHostings(t, server, same); status != http.StatusNotModified || body != "" {
			t.Errorf("com %s respondeu %d e %d bytes", same, status, len(body))
		}
	}

	openRoom(t, server, createRoom)
	if status, _, _ := getHostings(t, server, etag); status != http.StatusOK {
		t.Errorf("a lista mudou e a resposta foi %d", status)
	}
}
