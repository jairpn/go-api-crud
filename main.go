package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Tarefa representa um item do nosso CRUD
type Tarefa struct {
	ID        int    `json:"id"`
	Titulo    string `json:"titulo"`
	Concluida bool   `json:"concluida"`
}

// Lista em memória que guarda as tarefas enquanto o servidor estiver rodando
var tarefas = []Tarefa{
	{ID: 1, Titulo: "Aprender Go", Concluida: false},
	{ID: 2, Titulo: "Criar API REST", Concluida: false},
}

// Middleware que adiciona os cabeçalhos de CORS em toda resposta
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// Handler que trata a rota /tarefas — decide entre listar (GET) ou criar (POST)
func tarefasHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(tarefas)

	case http.MethodPost:
		var novaTarefa Tarefa
		err := json.NewDecoder(r.Body).Decode(&novaTarefa)
		if err != nil {
			http.Error(w, `{"erro":"JSON inválido"}`, http.StatusBadRequest)
			return
		}

		novoID := 1
		for _, t := range tarefas {
			if t.ID >= novoID {
				novoID = t.ID + 1
			}
		}
		novaTarefa.ID = novoID

		tarefas = append(tarefas, novaTarefa)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(novaTarefa)

	default:
		http.Error(w, `{"erro":"Método não permitido"}`, http.StatusMethodNotAllowed)
	}
}

// Handler que trata a rota /tarefas/{id} — decide entre buscar (GET), atualizar (PUT) ou remover (DELETE)
func tarefaPorIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idTexto := strings.TrimPrefix(r.URL.Path, "/tarefas/")
	id, err := strconv.Atoi(idTexto)
	if err != nil {
		http.Error(w, `{"erro":"ID inválido"}`, http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		for _, t := range tarefas {
			if t.ID == id {
				json.NewEncoder(w).Encode(t)
				return
			}
		}
		http.Error(w, `{"erro":"Tarefa não encontrada"}`, http.StatusNotFound)

	case http.MethodPut:
		var tarefaAtualizada Tarefa
		err := json.NewDecoder(r.Body).Decode(&tarefaAtualizada)
		if err != nil {
			http.Error(w, `{"erro":"JSON inválido"}`, http.StatusBadRequest)
			return
		}

		for i, t := range tarefas {
			if t.ID == id {
				tarefas[i].Titulo = tarefaAtualizada.Titulo
				tarefas[i].Concluida = tarefaAtualizada.Concluida
				json.NewEncoder(w).Encode(tarefas[i])
				return
			}
		}
		http.Error(w, `{"erro":"Tarefa não encontrada"}`, http.StatusNotFound)

	case http.MethodDelete:
		for i, t := range tarefas {
			if t.ID == id {
				tarefas = append(tarefas[:i], tarefas[i+1:]...)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		http.Error(w, `{"erro":"Tarefa não encontrada"}`, http.StatusNotFound)

	default:
		http.Error(w, `{"erro":"Método não permitido"}`, http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Servidor Go rodando!")
	}))

	http.HandleFunc("/tarefas", corsMiddleware(tarefasHandler))
	http.HandleFunc("/tarefas/", corsMiddleware(tarefaPorIDHandler))

	fmt.Println("Servidor iniciado em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}