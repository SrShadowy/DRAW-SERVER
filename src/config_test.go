package main

import (
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestConfigDefaults(t *testing.T) {
	cfg, err := loadConfig(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.port != defaultPort {
		t.Errorf("porta %d, esperava %d", cfg.port, defaultPort)
	}
	if !cfg.temporarySecret || len(cfg.secret) != minSecretBytes {
		t.Errorf("esperava um segredo sorteado de %d bytes", minSecretBytes)
	}
}

func TestConfigReadsEnvironment(t *testing.T) {
	secret := strings.Repeat("s", minSecretBytes)
	cfg, err := loadConfig(env(map[string]string{"PORT": "8080", "DRAW_SERVER_SECRET": secret}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.port != 8080 || string(cfg.secret) != secret || cfg.temporarySecret {
		t.Errorf("a configuração não seguiu o ambiente: porta %d", cfg.port)
	}
}

func TestConfigRejectsBadPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "-1", "65536", "80 "} {
		if _, err := loadConfig(env(map[string]string{"PORT": port})); err == nil {
			t.Errorf("aceitou PORT=%q", port)
		}
	}
}

func TestShortSecretIsRejectedWithoutLeaking(t *testing.T) {
	const secret = "curto-demais"
	_, err := loadConfig(env(map[string]string{"DRAW_SERVER_SECRET": secret}))
	if err == nil {
		t.Fatal("aceitou um segredo curto")
	}
	if strings.Contains(err.Error(), secret) {
		t.Error("o segredo apareceu na mensagem de erro")
	}
}

func TestShortAdminKeyIsRejected(t *testing.T) {
	if _, err := loadConfig(env(map[string]string{"DRAW_SERVER_ADMIN_KEY": "1234"})); err == nil {
		t.Error("aceitou uma chave de administrador fácil de chutar")
	}
}

func TestServerName(t *testing.T) {
	for given, want := range map[string]string{
		"":                       defaultName,
		"  Clube de ilustração ": "Clube de ilustração",
		"Clube\nHEALTH: FALHOU":  "Clube HEALTH: FALHOU", // não pode forjar outra linha da resposta
	} {
		cfg, err := loadConfig(env(map[string]string{"DRAW_SERVER_NAME": given}))
		if err != nil || cfg.site.Name != want {
			t.Errorf("DRAW_SERVER_NAME=%q virou %q (%v), esperava %q", given, cfg.site.Name, err, want)
		}
	}
}

func TestBadServerNameIsRejected(t *testing.T) {
	for _, name := range []string{"   ", strings.Repeat("a", maxNameBytes+1)} {
		if _, err := loadConfig(env(map[string]string{"DRAW_SERVER_NAME": name})); err == nil {
			t.Errorf("aceitou DRAW_SERVER_NAME=%q", name)
		}
	}
}
