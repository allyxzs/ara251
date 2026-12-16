// Servidor local do ARA 251 — só 127.0.0.1, só biblioteca padrão.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		fmt.Fprintf(w, `{"ok":true,"agente":%q,"porta":%d}`, nomeAgente, portaAgente)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(demo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"erro":"use POST"}`, http.StatusMethodNotAllowed)
			return
		}
		var entrada Entrada
		if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"erro":%q}`, "JSON inválido: "+err.Error())
			return
		}
		analise, err := analisar(entrada)
		if err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"erro":%q}`, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(analise)
	})
	return mux
}

func serve(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 251 em http://%s (Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
