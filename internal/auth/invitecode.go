package auth

import "crypto/rand"

// Alfabeto sem 0/O/1/I para evitar confusão quando alguém dita o código em
// voz alta ou digita de uma foto da tela.
const inviteAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
const inviteCodeLen = 8

// generateInviteCode gera um código curto, não é um segredo criptográfico
// (é feito pra ser compartilhado), só precisa ser difícil de adivinhar.
func generateInviteCode() (string, error) {
	b := make([]byte, inviteCodeLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = inviteAlphabet[int(b[i])%len(inviteAlphabet)]
	}
	return string(b), nil
}
