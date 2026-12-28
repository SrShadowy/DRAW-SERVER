// Package wire tem as mensagens do contrato (docs/CONTRATO.md) e a conferência do que chega.
package wire

import (
	"encoding/json"
	"unicode/utf8"
)

const (
	Version      = 1
	MaxTextBytes = 4 << 10
	MaxDataBytes = 64 << 10
)

// Os mesmos limites do DRAW, em coop_protocol.hpp.
const (
	maxRoomNameBytes = 64
	maxHostNameBytes = 32
	minCapacity      = 2
	maxCapacity      = 8
	maxProtocol      = 65535
)

type Create struct {
	Name     string
	Host     string
	Capacity int
	Locked   bool
	Listed   bool
	Protocol int

	// Só vêm quando o anfitrião está voltando para uma sala que já era dele.
	ID       string
	OwnerKey string
}

func (c Create) Returning() bool { return c.ID != "" }

type Created struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	OwnerKey string `json:"owner_key"`
}

func NewCreated(id, ownerKey string) Created {
	return Created{Type: "created", ID: id, OwnerKey: ownerKey}
}

// DecodeCreate lê a primeira mensagem do anfitrião. O erro é sempre um Code.
func DecodeCreate(data []byte) (Create, error) {
	var message struct {
		Type     string `json:"type"`
		Version  int    `json:"version"`
		Name     string `json:"name"`
		Host     string `json:"host"`
		Capacity int    `json:"capacity"`
		Locked   *bool  `json:"locked"`
		Listed   *bool  `json:"listed"`
		Protocol int    `json:"protocol"`
		ID       string `json:"id"`
		OwnerKey string `json:"owner_key"`
	}
	// O pacote json troca UTF-8 inválido por outro caractere sem avisar.
	if !utf8.Valid(data) || json.Unmarshal(data, &message) != nil || message.Type != "create" {
		return Create{}, BadRequest
	}
	if message.Version != Version {
		return Create{}, UnsupportedVersion
	}

	name, nameOK := cleanName(message.Name, maxRoomNameBytes)
	host, hostOK := cleanName(message.Host, maxHostNameBytes)
	if !nameOK || !hostOK {
		return Create{}, BadRequest
	}
	if message.Capacity < minCapacity || message.Capacity > maxCapacity {
		return Create{}, BadRequest
	}
	if message.Protocol < 1 || message.Protocol > maxProtocol {
		return Create{}, BadRequest
	}
	// Sem valor suposto: errar aqui mostraria uma sala que era para ficar escondida.
	if message.Locked == nil || message.Listed == nil {
		return Create{}, BadRequest
	}
	if (message.ID == "") != (message.OwnerKey == "") {
		return Create{}, BadRequest
	}

	return Create{
		Name:     name,
		Host:     host,
		Capacity: message.Capacity,
		Locked:   *message.Locked,
		Listed:   *message.Listed,
		Protocol: message.Protocol,
		ID:       message.ID,
		OwnerKey: message.OwnerKey,
	}, nil
}

type HostMessage string

const (
	Alive HostMessage = "alive"
	Close HostMessage = "close"
)

// DecodeHostMessage lê o que o anfitrião manda depois de a sala existir.
func DecodeHostMessage(data []byte) (HostMessage, error) {
	var message struct {
		Type HostMessage `json:"type"`
	}
	if json.Unmarshal(data, &message) != nil {
		return "", BadRequest
	}
	switch message.Type {
	case Alive, Close:
		return message.Type, nil
	}
	return "", BadRequest
}
