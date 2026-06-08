package middleware

import (
	"encoding/json"
	"strconv"
)

func errorJSON(code, message, requestID string) []byte {
	body, _ := json.Marshal(map[string]any{
		"error": map[string]string{
			"code":       code,
			"message":    message,
			"request_id": requestID,
		},
	})
	return body
}

func itoa(v int) string {
	return strconv.Itoa(v)
}
