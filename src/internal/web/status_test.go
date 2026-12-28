package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/SrShadowy/draw_server/internal/limit"
)

func getStatus(t *testing.T, server testServer) (int, status) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.url+"/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var current status
	if response.StatusCode == http.StatusOK {
		if err := json.NewDecoder(response.Body).Decode(&current); err != nil {
			t.Fatal(err)
		}
	}
	return response.StatusCode, current
}

func TestStatusCountsEverything(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, channel := pair(t, server, host, created.ID)
	openRoom(t, server, strings.Replace(createRoom, `"listed":true`, `"listed":false`, 1))

	const sent = 3_000_000
	go sendBytes(t.Context(), guest, randomBytes(sent))
	if _, err := receiveBytes(t.Context(), channel, sent); err != nil {
		t.Fatal(err)
	}

	// O último pedaço é contado logo depois de entregue, então a soma pode chegar um instante depois.
	var current status
	eventually(t, "o tráfego ser somado", func() bool {
		_, current = getStatus(t, server)
		return current.Traffic.RelayedMB == sent/bytesPerMB
	})
	if want := (roomStatus{Open: 2, Listed: 1, Hidden: 1}); current.Rooms != want {
		t.Errorf("salas %+v, esperava %+v", current.Rooms, want)
	}
	if current.PeopleOnline != 3 || current.Connections != 4 {
		t.Errorf("%d pessoas e %d conexões, esperava 3 e 4", current.PeopleOnline, current.Connections)
	}
	if current.Memory.NowMB <= 0 || current.Memory.PeakMB <= 0 {
		t.Errorf("sem medida de memória: %+v", current.Memory)
	}
}

func TestReportDoesNotResetStatus(t *testing.T) {
	server := startServer(t)
	server.refused.Add(5)
	server.report()
	if _, current := getStatus(t, server); current.Refused != 5 {
		t.Errorf("o resumo do log zerou o total: %d recusas", current.Refused)
	}
}

func TestStatusIsLimited(t *testing.T) {
	server := startServer(t)
	server.limits.listings = limit.NewRate(1, time.Hour)
	for _, want := range []int{http.StatusOK, http.StatusTooManyRequests} {
		if got, _ := getStatus(t, server); got != want {
			t.Errorf("respondeu %d, esperava %d", got, want)
		}
	}
}

func TestStatusDoesNotRevealInvites(t *testing.T) {
	server := startServer(t)
	_, created := openRoom(t, server, strings.Replace(createRoom, `"listed":true`, `"listed":false`, 1))
	response, err := http.Get(server.url + "/status")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{created.ID, created.OwnerKey, "127.0.0.1"} {
		if strings.Contains(string(body), secret) {
			t.Errorf("%q apareceu no status", secret)
		}
	}
}
