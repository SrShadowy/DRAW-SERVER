package wire

import (
	"errors"
	"strings"
	"testing"
)

const validCreate = `{"type":"create","version":1,"name":"Desenho livre","host":"Shadowy",
	"capacity":8,"locked":false,"listed":true,"protocol":15}`

func TestDecodeCreate(t *testing.T) {
	create, err := DecodeCreate([]byte(validCreate))
	if err != nil {
		t.Fatal(err)
	}
	want := Create{Name: "Desenho livre", Host: "Shadowy", Capacity: 8, Listed: true, Protocol: 15}
	if create != want {
		t.Errorf("leu %+v, esperava %+v", create, want)
	}
}

func TestDecodeCreateIgnoresUnknownFields(t *testing.T) {
	message := strings.Replace(validCreate, `"type"`, `"futuro":[1,2],"type"`, 1)
	if _, err := DecodeCreate([]byte(message)); err != nil {
		t.Errorf("recusou campo desconhecido: %v", err)
	}
}

func TestDecodeCreateRejects(t *testing.T) {
	cases := []struct {
		name, old, new string
		code           Code
	}{
		{"JSON quebrado", `}`, ``, BadRequest},
		{"outro tipo", `"create"`, `"join"`, BadRequest},
		{"versão futura", `"version":1`, `"version":2`, UnsupportedVersion},
		{"sem versão", `"version":1,`, ``, UnsupportedVersion},
		{"nome vazio", `Desenho livre`, `  `, BadRequest},
		{"nome comprido", `Desenho livre`, strings.Repeat("a", maxRoomNameBytes+1), BadRequest},
		{"UTF-8 inválido", `Desenho livre`, "\xff", BadRequest},
		{"apelido comprido", `Shadowy`, strings.Repeat("a", maxHostNameBytes+1), BadRequest},
		{"uma vaga", `"capacity":8`, `"capacity":1`, BadRequest},
		{"vagas demais", `"capacity":8`, `"capacity":9`, BadRequest},
		{"sem dizer se tem senha", `"locked":false,`, ``, BadRequest},
		{"sem dizer se é visível", `"listed":true,`, ``, BadRequest},
		{"sem protocolo", `"protocol":15`, `"protocol":0`, BadRequest},
		{"ID sem chave", `"type"`, `"id":"KXPT7M2Q","type"`, BadRequest},
		{"chave sem ID", `"type"`, `"owner_key":"abc","type"`, BadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := DecodeCreate([]byte(strings.Replace(validCreate, c.old, c.new, 1)))
			if !errors.Is(err, c.code) {
				t.Errorf("devolveu %v, esperava %v", err, c.code)
			}
		})
	}
}

func TestCleanName(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"acentos ficam", "Sala do João", "Sala do João"},
		{"espaços se juntam", "  Sala \n\t do   João ", "Sala do João"},
		{"controle sai", "Sa\x00la\x1b", "Sala"},
		{"texto invertido sai", "Sala\u202Egpj", "Salagpj"},
		{"invisível sai", "Sa\u200Bla\uFEFF", "Sala"},
		{"emoji composto fica", "👩‍🎨 arte", "👩‍🎨 arte"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, ok := CleanName(c.in, maxRoomNameBytes); !ok || got != c.want {
				t.Errorf("virou %q (%v), esperava %q", got, ok, c.want)
			}
		})
	}
}

func TestInvisibleNameIsRejected(t *testing.T) {
	if got, ok := CleanName("\u200B\u202E \n", maxRoomNameBytes); ok {
		t.Errorf("aceitou um nome que ninguém vê: %q", got)
	}
}

func TestEveryCodeHasDescription(t *testing.T) {
	codes := []Code{BadRequest, UnsupportedVersion, RoomNotFound, RoomFull, HostUnavailable,
		OwnerKeyInvalid, TicketInvalid, RoomRemoved, RateLimited, ServerFull}
	for _, code := range codes {
		if NewErrorMessage(code).Message == "" {
			t.Errorf("%s sem frase", code)
		}
	}
}
