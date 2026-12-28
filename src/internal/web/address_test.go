package web

import (
	"net/http/httptest"
	"testing"
)

func TestClientAddress(t *testing.T) {
	const header = "X-Forwarded-For"
	cases := []struct {
		name, remote, configured, value, want string
	}{
		{"direto", "203.0.113.7:5000", "", "", "203.0.113.7"},
		{"cabeçalho inventado sem intermediário", "203.0.113.7:5000", "", "198.51.100.1", "203.0.113.7"},
		{"atrás de intermediário", "10.0.0.1:5000", header, "198.51.100.1", "198.51.100.1"},
		{"cliente tentou se passar por outro", "10.0.0.1:5000", header, "1.1.1.1, 198.51.100.1", "198.51.100.1"},
		{"intermediário não mandou", "10.0.0.1:5000", header, "", "10.0.0.1"},
		{"valor estragado", "10.0.0.1:5000", header, "oi", "10.0.0.1"},
		{"IPv6 conta a casa", "[2001:db8:1:2:aaaa::1]:5000", "", "", "2001:db8:1:2::/64"},
		{"IPv4 dentro de IPv6", "[::ffff:203.0.113.7]:5000", "", "", "203.0.113.7"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/", nil)
			request.RemoteAddr = c.remote
			if c.value != "" {
				request.Header.Set(header, c.value)
			}
			if got := clientAddress(request, c.configured); got != c.want {
				t.Errorf("%s, esperava %s", got, c.want)
			}
		})
	}
}
