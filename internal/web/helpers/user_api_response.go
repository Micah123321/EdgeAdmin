package helpers

import (
	"encoding/json"
	"github.com/iwind/TeaGo/actions"
)

func WriteUserAPIData(action *actions.ActionObject, status int, data any) {
	WriteUserAPIJSON(action, status, map[string]any{
		"ok":   true,
		"data": data,
	})
}

func WriteUserAPIError(action *actions.ActionObject, status int, message string) {
	WriteUserAPIJSON(action, status, map[string]any{
		"ok":      false,
		"message": message,
	})
}

func WriteUserAPIJSON(action *actions.ActionObject, status int, payload map[string]any) {
	action.AddHeader("Content-Type", "application/json; charset=utf-8")
	action.ResponseWriter.WriteHeader(status)
	encoder := json.NewEncoder(action.ResponseWriter)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}
