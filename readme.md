# API RESTful de Usuários com Go e Gorilla Mux

Este projeto é um exemplo simples de uma **API RESTful em Go** usando o pacote **Gorilla Mux**.

A API permite cadastrar, listar, buscar, atualizar e remover usuários usando dados em memória.

> Observação: como os dados ficam em memória, eles são perdidos quando o servidor é encerrado.
> Em um projeto real, o próximo passo seria integrar com MySQL, PostgreSQL ou outro banco de dados.

---

## Estrutura do projeto

```txt
usuarios-api/
├── go.mod
├── main.go
├── models/
│   └── usuario.go
├── storage/
│   └── memory.go
├── handlers/
│   └── usuario_handler.go
└── routes/
    └── routes.go
```

---

## Tecnologias usadas

- Go
- Gorilla Mux
- JSON
- API REST
- Armazenamento em memória

---

## Campos do usuário

Cada usuário possui os seguintes campos:

```json
{
  "id": 1,
  "nome": "Diogo Dolce",
  "telefone": "(44) 99999-9999",
  "email": "diogo@email.com",
  "endereco": "Maringá - PR"
}
```

| Campo    | Tipo   | Descrição                      |
| -------- | ------ | -------------------------------- |
| id       | int    | Identificador único do usuário |
| nome     | string | Nome do usuário                 |
| telefone | string | Telefone do usuário             |
| email    | string | E-mail do usuário               |
| endereco | string | Campo genérico para endereço   |

---

## Como criar o projeto

Crie uma pasta para o projeto:

```bash
mkdir usuarios-api
cd usuarios-api
```

Inicie o módulo Go:

```bash
go mod init github.com/seu-usuario/usuarios-api
```

Instale o Gorilla Mux:

```bash
go get -u github.com/gorilla/mux
```

Depois crie a estrutura de pastas:

```bash
mkdir models storage handlers routes
```

---

## Como rodar a API

Dentro da pasta do projeto, execute:

```bash
go mod tidy
go run .
```

Se tudo estiver correto, o terminal exibirá algo parecido com:

```txt
Servidor rodando em http://localhost:8080
Rotas disponíveis:
GET    /api/usuarios
GET    /api/usuarios/{id}
POST   /api/usuarios
PUT    /api/usuarios/{id}
DELETE /api/usuarios/{id}
```

A API ficará disponível em:

```txt
http://localhost:8080
```

---

## Rotas da API

| Método | Rota               | Função                        |
| ------- | ------------------ | ------------------------------- |
| GET     | /                  | Verifica se a API está rodando |
| GET     | /api/usuarios      | Lista todos os usuários        |
| GET     | /api/usuarios/{id} | Busca um usuário pelo ID       |
| POST    | /api/usuarios      | Cria um novo usuário           |
| PUT     | /api/usuarios/{id} | Atualiza um usuário            |
| DELETE  | /api/usuarios/{id} | Remove um usuário              |

---

## Testando a API

Você pode testar usando:

- Postman
- Insomnia
- Thunder Client no VS Code
- curl pelo terminal

---

## 1. Verificar se a API está online

### Requisição

```http
GET http://localhost:8080/
```

### Resposta esperada

```json
{
  "mensagem": "API de usuários rodando"
}
```

---

## 2. Criar usuário

### Requisição

```http
POST http://localhost:8080/api/usuarios
```

### Body JSON

```json
{
  "nome": "Diogo Dolce",
  "telefone": "(44) 99999-9999",
  "email": "diogo@email.com",
  "endereco": "Maringá - PR"
}
```

### Resposta esperada

```json
{
  "id": 1,
  "nome": "Diogo Dolce",
  "telefone": "(44) 99999-9999",
  "email": "diogo@email.com",
  "endereco": "Maringá - PR"
}
```

---

## 3. Listar usuários

### Requisição

```http
GET http://localhost:8080/api/usuarios
```

### Resposta esperada

```json
[
  {
    "id": 1,
    "nome": "Diogo Dolce",
    "telefone": "(44) 99999-9999",
    "email": "diogo@email.com",
    "endereco": "Maringá - PR"
  }
]
```

---

## 4. Buscar usuário por ID

### Requisição

```http
GET http://localhost:8080/api/usuarios/1
```

### Resposta esperada

```json
{
  "id": 1,
  "nome": "Diogo Dolce",
  "telefone": "(44) 99999-9999",
  "email": "diogo@email.com",
  "endereco": "Maringá - PR"
}
```

---

## 5. Atualizar usuário

### Requisição

```http
PUT http://localhost:8080/api/usuarios/1
```

### Body JSON

```json
{
  "nome": "Diogo Atualizado",
  "telefone": "(44) 98888-7777",
  "email": "diogo.novo@email.com",
  "endereco": "Sarandi - PR"
}
```

### Resposta esperada

```json
{
  "id": 1,
  "nome": "Diogo Atualizado",
  "telefone": "(44) 98888-7777",
  "email": "diogo.novo@email.com",
  "endereco": "Sarandi - PR"
}
```

---

## 6. Remover usuário

### Requisição

```http
DELETE http://localhost:8080/api/usuarios/1
```

### Resposta esperada

```json
{
  "mensagem": "Usuário removido com sucesso"
}
```

---

## Testando com curl

### Criar usuário

```bash
curl -X POST http://localhost:8080/api/usuarios \
  -H "Content-Type: application/json" \
  -d '{
    "nome": "Diogo Dolce",
    "telefone": "(44) 99999-9999",
    "email": "diogo@email.com",
    "endereco": "Maringá - PR"
  }'
```

### Listar usuários

```bash
curl http://localhost:8080/api/usuarios
```

### Buscar por ID

```bash
curl http://localhost:8080/api/usuarios/1
```

### Atualizar usuário

```bash
curl -X PUT http://localhost:8080/api/usuarios/1 \
  -H "Content-Type: application/json" \
  -d '{
    "nome": "Diogo Atualizado",
    "telefone": "(44) 98888-7777",
    "email": "diogo.novo@email.com",
    "endereco": "Sarandi - PR"
  }'
```

### Remover usuário

```bash
curl -X DELETE http://localhost:8080/api/usuarios/1
```

---

## Explicação rápida da arquitetura

### `models`

Contém as estruturas de dados do sistema.

Exemplo:

```go
type Usuario struct {
    ID       int    `json:"id"`
    Nome     string `json:"nome"`
    Telefone string `json:"telefone"`
    Email    string `json:"email"`
    Endereco string `json:"endereco"`
}
```

---

### `storage`

Simula um banco de dados usando um `map`.

```go
usuarios map[int]models.Usuario
```

Essa camada guarda, busca, atualiza e remove os usuários.

---

### `handlers`

Contém as funções que recebem as requisições HTTP.

Exemplo:

```go
func (h *UsuarioHandler) CriarUsuario(w http.ResponseWriter, r *http.Request)
```

Essa camada lê o JSON enviado pelo cliente, chama o storage e devolve uma resposta JSON.

---

### `routes`

Organiza as rotas da API.

Exemplo:

```go
api.HandleFunc("/usuarios", usuarioHandler.CriarUsuario).Methods(http.MethodPost)
```

---

### `main.go`

É o ponto de entrada da aplicação.

Ele cria o storage, configura os handlers, registra as rotas e inicia o servidor HTTP.

---

## Fluxo básico da API

```txt
Cliente
  ↓
Rota Gorilla Mux
  ↓
Handler
  ↓
Storage em memória
  ↓
Resposta JSON
```

---

## Verbos HTTP usados

| Verbo  | Uso                 |
| ------ | ------------------- |
| GET    | Buscar/listar dados |
| POST   | Criar dados         |
| PUT    | Atualizar dados     |
| DELETE | Remover dados       |

---

## Possíveis melhorias futuras

- Integrar com banco de dados MySQL
- Integrar com PostgreSQL
- Criar autenticação JWT
- Criar validação mais completa dos campos
- Adicionar logs
- Criar testes automatizados
- Criar Dockerfile
- Separar camada de service
- Criar documentação com Swagger

---

## Resumo

Este projeto é uma base simples para entender como criar uma API REST em Go usando Gorilla Mux.

Ele demonstra como:

- Como criar rotas
- Como receber JSON
- Como devolver JSON
- Como trabalhar com métodos HTTP
- Como organizar o projeto em pacotes
- Simula um banco de dados em memória
