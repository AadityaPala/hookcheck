package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func sign(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func randomID(prefix string) string {
	b := make([]byte, 7)
	rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func newPaymentEvent(amount int) ([]byte, error) {
	entity := map[string]any{"id": randomID("pay_"), "amount": amount}

	return json.Marshal(map[string]any {
		"event":	"payment.captured",
		"payload": map[string]any{"payment": map[string]any{"entity": entity}},
	})
}