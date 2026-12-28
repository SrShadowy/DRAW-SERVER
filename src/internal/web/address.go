package web

import (
	"net/http"
	"net/netip"
	"strings"
)

// Uma casa com IPv6 recebe uma rede inteira. Contar cada endereço daria limites sem fim a ela.
const ipv6HomeBits = 64

// clientAddress identifica a internet de quem conecta. O header só vale quando a configuração diz
// que há um intermediário: sem ele, qualquer um escreveria ali o que quisesse.
func clientAddress(r *http.Request, header string) string {
	if header != "" {
		// Numa lista, só o último foi escrito pelo intermediário; os outros vieram do cliente.
		values := strings.Split(strings.Join(r.Header.Values(header), ","), ",")
		if address, err := netip.ParseAddr(strings.TrimSpace(values[len(values)-1])); err == nil {
			return homeOf(address)
		}
	}
	direct, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return homeOf(direct.Addr())
}

func homeOf(address netip.Addr) string {
	address = address.Unmap().WithZone("")
	if address.Is4() {
		return address.String()
	}
	return netip.PrefixFrom(address, ipv6HomeBits).Masked().String()
}
