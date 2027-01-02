package wire

import "encoding/json"

// Goodbye repete em texto o código do Close, para quem está atrás de um intermediário que o engole.
type Goodbye struct {
	Type string `json:"type"`
	Code int    `json:"code"`
}

func NewGoodbye(code int) Goodbye { return Goodbye{Type: "goodbye", Code: code} }

// WantsGoodbye lê, na primeira mensagem de qualquer rota, se o cliente entende a despedida em texto.
func WantsGoodbye(data []byte) bool {
	var message struct {
		Goodbye bool `json:"goodbye"`
	}
	return json.Unmarshal(data, &message) == nil && message.Goodbye
}
