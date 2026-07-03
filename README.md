# CRUD de Tarefas — API em Go + HTML puro

Projeto de teste de um CRUD simples, com backend em Go (dados em memória) e frontend em HTML puro com JavaScript.

## Estrutura do projeto

- `main.go` → API backend em Go, escutando em `http://localhost:8080`
- `index.html` → Frontend em HTML puro + JavaScript, consome a API via `fetch()`

## Pré-requisitos

- [Go](https://go.dev/dl/) instalado (versão 1.21 ou superior)
- Um navegador web

## Como rodar o backend

1. Clone o repositório:
git clone https://github.com/jairpn/go-api-crud.git
2. Entre na pasta do projeto:
cd go-api-crud
3. Rode o servidor:
go run main.go
4. O servidor vai subir em `http://localhost:8080`

## Como rodar o frontend

1. Com o backend já rodando, abra o arquivo `index.html` diretamente no navegador (duplo clique ou "Abrir com" → seu navegador).
2. A página vai se conectar automaticamente à API em `http://localhost:8080`.

## Funcionalidades

- Listar tarefas
- Buscar tarefa por ID
- Criar nova tarefa
- Marcar/desmarcar tarefa como concluída
- Excluir tarefa

## Endpoints da API

| Método | Rota            | Descrição                  |
|--------|-----------------|-----------------------------|
| GET    | `/tarefas`       | Lista todas as tarefas      |
| GET    | `/tarefas/{id}`  | Busca uma tarefa pelo ID    |
| POST   | `/tarefas`       | Cria uma nova tarefa        |
| PUT    | `/tarefas/{id}`  | Atualiza uma tarefa         |
| DELETE | `/tarefas/{id}`  | Remove uma tarefa           |

## Observações

- Os dados são armazenados **em memória** — ao reiniciar o servidor, a lista volta ao estado inicial.
- Projeto criado para fins de estudo/teste.