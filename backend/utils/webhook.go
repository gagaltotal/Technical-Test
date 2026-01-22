package utils

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
)

func SendWebhook(payload any) {
	body, _ := json.Marshal(payload)
	http.Post(os.Getenv("WEBHOOK_URL"), "application/json", bytes.NewBuffer(body))
}
