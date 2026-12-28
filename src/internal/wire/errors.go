package wire

// Code é o que o DRAW lê para decidir o que mostrar. Depois de publicado, não muda de significado.
type Code string

const (
	BadRequest         Code = "bad_request"
	UnsupportedVersion Code = "unsupported_version"
	RoomNotFound       Code = "room_not_found"
	RoomFull           Code = "room_full"
	HostUnavailable    Code = "host_unavailable"
	OwnerKeyInvalid    Code = "owner_key_invalid"
	TicketInvalid      Code = "ticket_invalid"
	RoomRemoved        Code = "room_removed"
	RateLimited        Code = "rate_limited"
	ServerFull         Code = "server_full"
)

var descriptions = map[Code]string{
	BadRequest:         "Mensagem inválida ou fora de hora.",
	UnsupportedVersion: "Esta versão do DRAW não conversa com o servidor. Atualize o programa.",
	RoomNotFound:       "Essa sala não existe ou já fechou.",
	RoomFull:           "A sala está cheia.",
	HostUnavailable:    "O anfitrião não respondeu. Tente de novo daqui a pouco.",
	OwnerKeyInvalid:    "A chave não é a do dono desta sala.",
	TicketInvalid:      "Esse ingresso já foi usado ou venceu.",
	RoomRemoved:        "A sala foi removida pela administração.",
	RateLimited:        "Muitas tentativas. Espere um minuto.",
	ServerFull:         "O servidor está cheio. Tente mais tarde.",
}

func (c Code) Error() string { return string(c) }

type ErrorMessage struct {
	Type    string `json:"type"`
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

func NewErrorMessage(code Code) ErrorMessage {
	return ErrorMessage{Type: "error", Code: code, Message: descriptions[code]}
}
