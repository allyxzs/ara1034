package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func novoMux(porta int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara1034", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, err := Simular(CenarioDemo())
		if err != nil {
			escreverJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, res)
	})
	simular := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		var c Cenario
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		if err := dec.Decode(&c); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "invalid JSON: " + err.Error()})
			return
		}
		res, err := Simular(c)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, res)
	}
	mux.HandleFunc("/api/simular", simular)
	mux.HandleFunc("/api/simulate", simular)
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 1034 Biodiversity Lab at http://%s (Ctrl+C to stop)\n", endereco)
	return http.ListenAndServe(endereco, novoMux(porta))
}
