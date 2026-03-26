package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type QRService struct {
	secret []byte
}

func NewQRService(secret string) *QRService {
	return &QRService{secret: []byte(secret)}
}

func (q *QRService) GenerateToken(ticketID, eventID string) string {
	issuedAt := strconv.FormatInt(time.Now().Unix(), 10)
	payload := ticketID + "." + eventID + "." + issuedAt
	mac := hmac.New(sha256.New, q.secret)
	mac.Write([]byte(payload))
	return payload + "." + hex.EncodeToString(mac.Sum(nil))
}

func (q *QRService) ValidateToken(token string) (ticketID, eventID string, err error) {
	parts := strings.Split(token, ".")
	if len(parts) != 4 {
		return "", "", fmt.Errorf("invalid token format")
	}

	ticketID  = parts[0]
	eventID   = parts[1]
	issuedAt  := parts[2]
	signature := parts[3]

	payload := ticketID + "." + eventID + "." + issuedAt
	mac := hmac.New(sha256.New, q.secret)
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))

	// hmac.Equal защищает от timing attack
	if !hmac.Equal([]byte(signature), []byte(expected)) {
		return "", "", fmt.Errorf("invalid signature")
	}

	return ticketID, eventID, nil
}
