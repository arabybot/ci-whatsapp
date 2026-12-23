// Command serve stands in for ArabyBot's send API while the finished image runs in a real pipeline. It prints each
// message it takes.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: serve <certificate> <key>")
	}
	http.HandleFunc("/api/v1/messages/template", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer abk_test" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"success":false,"error_code":"INVALID_KEY","message_en":"wrong key"}`)

			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		delete(body, "reference")
		text, _ := json.Marshal(body)
		fmt.Println(string(text))
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "id": 1, "status": "accepted", "to": body["to"]})
	})
	log.Fatal(http.ListenAndServeTLS(":443", os.Args[1], os.Args[2], nil))
}
