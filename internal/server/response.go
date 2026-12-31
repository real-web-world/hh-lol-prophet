package server

import (
	"fmt"
	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"net/http"
)

// Response 统一响应结构。
type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg,omitempty"`
	Data any    `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, code int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = jsonx.MarshalWrite(w, resp)
}

func commonData(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, Response{Code: 0, Data: data})
}

func commonOK(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, Response{Code: 0})
}

func commonError(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusOK, Response{Code: 1, Msg: msg})
}

func commonErrorf(w http.ResponseWriter, format string, args ...any) {
	commonError(w, fmt.Sprintf(format, args...))
}
