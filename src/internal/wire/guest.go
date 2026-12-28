package wire

import "encoding/json"

type Knock struct {
	Type    string `json:"type"`
	Ticket  string `json:"ticket"`
	Visitor string `json:"visitor"`
}

func NewKnock(ticket, visitor string) Knock {
	return Knock{Type: "knock", Ticket: ticket, Visitor: visitor}
}

// Ready marca o ponto em que a conexão deixa de ser deste contrato e passa a ser do coop.
type Ready struct {
	Type string `json:"type"`
}

func NewReady() Ready { return Ready{Type: "ready"} }

// DecodeJoin devolve o ID que o convidado mandou. Se ele existe, quem sabe é o registro de salas.
func DecodeJoin(data []byte) (string, error) {
	var message struct {
		Type    string `json:"type"`
		Version int    `json:"version"`
		ID      string `json:"id"`
	}
	if json.Unmarshal(data, &message) != nil || message.Type != "join" {
		return "", BadRequest
	}
	if message.Version != Version {
		return "", UnsupportedVersion
	}
	if message.ID == "" {
		return "", BadRequest
	}
	return message.ID, nil
}

func DecodeChannel(data []byte) (ticket string, err error) {
	var message struct {
		Type   string `json:"type"`
		Ticket string `json:"ticket"`
	}
	if json.Unmarshal(data, &message) != nil || message.Type != "channel" || message.Ticket == "" {
		return "", BadRequest
	}
	return message.Ticket, nil
}
