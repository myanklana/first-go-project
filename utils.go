package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func jsonWriter(w http.ResponseWriter, H int, data any) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(H)
	json.NewEncoder(w).Encode(data)
	return

}

func cleanReq(r *http.Request, w http.ResponseWriter) {
	var req UserRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	var erro = 0
	if err != nil {
		erro = http.StatusBadRequest
		writeError(w, erro, "nome nao pode ser nulo")
		return
	}
	name := strings.TrimSpace(string(req.Name))
	if name == "" {
		writeError(w, erro, "nome nao pode ser nulo")
		return
	}

}
func writeError(w http.ResponseWriter, H int, msg string) {
	http.Error(w, msg, H)
}
