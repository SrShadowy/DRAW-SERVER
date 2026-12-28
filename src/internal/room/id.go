package room

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

const (
	// Sem 0, 1, I, L e O, que se confundem quando alguém dita o convite.
	idAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	idLength   = 8

	// Prefixos diferentes impedem que uma conta sirva no lugar da outra.
	ownerKeyPurpose = "draw_server/owner/v1:"
	visitorPurpose  = "draw_server/visitor/v1:"
	visitorBytes    = 8
)

func newID() string {
	// Um byte acima do último múltiplo do alfabeto favoreceria as primeiras letras.
	const fairLimit = 256 - 256%len(idAlphabet)

	id := make([]byte, 0, idLength)
	var random [1]byte
	for len(id) < idLength {
		rand.Read(random[:]) // não falha: sem sorteio do sistema, o Go encerra o programa
		if int(random[0]) < fairLimit {
			id = append(id, idAlphabet[int(random[0])%len(idAlphabet)])
		}
	}
	return string(id)
}

// ownerKey é calculada, e não guardada, para o dono recuperar a sala mesmo depois de o servidor
// reiniciar e esquecer tudo.
func ownerKey(secret []byte, id string) string {
	return hex.EncodeToString(sign(secret, ownerKeyPurpose+id))
}

func isOwner(secret []byte, id, key string) bool {
	return hmac.Equal([]byte(key), []byte(ownerKey(secret, id)))
}

// visitorCode deixa o anfitrião reconhecer a mesma internet sem saber o endereço dela. Muda de uma
// sala para outra, para dois anfitriões não conseguirem comparar.
func visitorCode(secret []byte, id, address string) string {
	return hex.EncodeToString(sign(secret, visitorPurpose+id+":"+address)[:visitorBytes])
}

func sign(secret []byte, text string) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(text))
	return mac.Sum(nil)
}
