package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
)

type Header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type Payload struct {
	Sub   int64  `json:"sub"` // user_id
	Name  string `json:"name"`
	Email string `json:"email"`
}

func CreateJwt(secret string, data Payload) (string, error) {
	headerBytes, err := json.Marshal(Header{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", err
	}
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	headerB64 := Base64UrlEncode(headerBytes)
	payloadB64 := Base64UrlEncode(payloadBytes)
	message := headerB64 + "." + payloadB64

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))
	sig := Base64UrlEncode(h.Sum(nil))

	return message + "." + sig, nil
}

func Base64UrlEncode(data []byte) string {
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(data)
}

func Base64UrlDecode(data string) ([]byte, error) {
	return base64.URLEncoding.WithPadding(base64.NoPadding).DecodeString(data)
}
