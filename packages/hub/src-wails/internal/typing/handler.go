package typing

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Handler struct {
	receiver TextReceiver
}

func NewHandler(receiver TextReceiver) http.Handler {
	return &Handler{receiver: receiver}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/ping":
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeJSON(w, http.StatusMethodNotAllowed, "请求方法不支持")
			return
		}
		writeJSON(w, http.StatusOK, "ok")
	case "/typing":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeJSON(w, http.StatusMethodNotAllowed, "请求方法不支持")
			return
		}
		h.receive(w, r)
	default:
		writeJSON(w, http.StatusNotFound, "请求路径不存在")
	}
}

func (h *Handler) receive(w http.ResponseWriter, r *http.Request) {
	var body map[string]json.RawMessage
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, "请求 JSON 无效")
		return
	}
	if err := requireJSONEnd(decoder); err != nil {
		writeJSON(w, http.StatusBadRequest, "请求 JSON 无效")
		return
	}

	rawText, exists := body["text"]
	if !exists || string(rawText) == "null" {
		writeJSON(w, http.StatusBadRequest, "text 必须是字符串")
		return
	}
	var text string
	if err := json.Unmarshal(rawText, &text); err != nil {
		writeJSON(w, http.StatusBadRequest, "text 必须是字符串")
		return
	}
	if err := h.receiver.Receive(text); err != nil {
		log.Printf("typing text receive failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, "文字接收失败")
		return
	}
	writeJSON(w, http.StatusOK, "ok")
}

func requireJSONEnd(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return &unexpectedJSONValueError{}
		}
		return err
	}
	return nil
}

type unexpectedJSONValueError struct{}

func (*unexpectedJSONValueError) Error() string {
	return "multiple JSON values"
}

func writeJSON(w http.ResponseWriter, status int, message string) {
	code := status
	if status >= 200 && status < 300 {
		code = 0
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(response{Code: code, Message: message})
}
