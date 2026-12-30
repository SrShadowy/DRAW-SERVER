package main

import (
	"crypto/rand"
	"fmt"
	"strconv"

	"github.com/SrShadowy/draw_server/internal/web"
	"github.com/SrShadowy/draw_server/internal/wire"
)

const (
	defaultPort = 10000 // a que o Render usa quando não define outra
	maxPort     = 65535

	// Tamanho da chave do HMAC-SHA256: menos que isso enfraquece a chave de dono das salas. A do
	// administrador segue a mesma régua.
	minSecretBytes = 32

	defaultName = "draw_server"
	// Folga para acento e emoji, longe do 1 KiB que o DRAW aceita ler do /health.
	maxNameBytes = 64
)

type config struct {
	port   int
	secret []byte

	// O segredo foi sorteado agora, então os convites morrem junto com o processo.
	temporarySecret bool

	site web.Options
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{port: defaultPort}

	if text := getenv("PORT"); text != "" {
		port, err := strconv.Atoi(text)
		if err != nil || port < 1 || port > maxPort {
			return config{}, fmt.Errorf("PORT=%q não é uma porta: use um número de 1 a %d", text, maxPort)
		}
		cfg.port = port
	}

	cfg.site.Name = defaultName
	if text := getenv("DRAW_SERVER_NAME"); text != "" {
		name, ok := wire.CleanName(text, maxNameBytes)
		if !ok {
			return config{}, fmt.Errorf("DRAW_SERVER_NAME=%q não serve: use de 1 a %d bytes visíveis", text, maxNameBytes)
		}
		cfg.site.Name = name
	}

	cfg.site.AddressHeader = getenv("DRAW_SERVER_IP_HEADER")
	cfg.site.AdminKey = getenv("DRAW_SERVER_ADMIN_KEY")
	if key := cfg.site.AdminKey; key != "" && len(key) < minSecretBytes {
		return config{}, tooShort("DRAW_SERVER_ADMIN_KEY", key)
	}

	secret := getenv("DRAW_SERVER_SECRET")
	if secret == "" {
		cfg.secret = make([]byte, minSecretBytes)
		rand.Read(cfg.secret) // não falha: sem sorteio do sistema, o Go encerra o programa
		cfg.temporarySecret = true
		return cfg, nil
	}
	if len(secret) < minSecretBytes {
		return config{}, tooShort("DRAW_SERVER_SECRET", secret)
	}
	cfg.secret = []byte(secret)
	return cfg, nil
}

// O valor não entra na mensagem, porque ela vai para o log.
func tooShort(name, value string) error {
	return fmt.Errorf("%s tem %d bytes: use pelo menos %d", name, len(value), minSecretBytes)
}
