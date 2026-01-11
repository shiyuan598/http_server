package response

import (
	"encoding/json"
	"net/http"
)

type Result[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func OK[T any](w http.ResponseWriter, data T) {
	WriteJSON(w, http.StatusOK, Result[T]{
		Code: 0,
		Msg:  "ok",
		Data: data,
	})
}

func Error(w http.ResponseWriter, code int, msg string) {
	WriteJSON(w, http.StatusOK, Result[any]{
		Code: code,
		Msg:  msg,
	})
}
