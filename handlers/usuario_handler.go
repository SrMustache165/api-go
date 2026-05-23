package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/SrMustache165/api-go/models"
	"github.com/SrMustache165/api-go/storage"
)

type UsuarioHandler struct {
	store *storage.MemoryStore
}

func NewUsuarioHandler(store *storage.MemoryStore) *UsuarioHandler {
	return &UsuarioHandler{
		store: store,
	}
}

func responderJSON(w http.ResponseWriter, status int, dados interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(dados)
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responderJSON(w, status, map[string]string{
		"erro": mensagem,
	})
}

func (h *UsuarioHandler) ListarUsuarios(w http.ResponseWriter, r *http.Request) {
	usuarios := h.store.ListarTodos()
	responderJSON(w, http.StatusOK, usuarios)
}

func (h *UsuarioHandler) BuscarUsuario(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	id, err := strconv.Atoi(params["id"])
	if err != nil {
		responderErro(w, http.StatusBadRequest, "ID inválido")
		return
	}

	usuario, existe := h.store.BuscarPorID(id)
	if !existe {
		responderErro(w, http.StatusNotFound, "Usuário não encontrado")
		return
	}

	responderJSON(w, http.StatusOK, usuario)
}

func (h *UsuarioHandler) CriarUsuario(w http.ResponseWriter, r *http.Request) {
	var usuario models.Usuario

	err := json.NewDecoder(r.Body).Decode(&usuario)
	if err != nil {
		responderErro(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	if usuario.Nome == "" || usuario.Email == "" {
		responderErro(w, http.StatusBadRequest, "Nome e email são obrigatórios")
		return
	}

	usuarioCriado := h.store.Criar(usuario)

	responderJSON(w, http.StatusCreated, usuarioCriado)
}

func (h *UsuarioHandler) AtualizarUsuario(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	id, err := strconv.Atoi(params["id"])
	if err != nil {
		responderErro(w, http.StatusBadRequest, "ID inválido")
		return
	}

	var usuario models.Usuario

	err = json.NewDecoder(r.Body).Decode(&usuario)
	if err != nil {
		responderErro(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	if usuario.Nome == "" || usuario.Email == "" {
		responderErro(w, http.StatusBadRequest, "Nome e email são obrigatórios")
		return
	}

	usuarioAtualizado, err := h.store.Atualizar(id, usuario)
	if err != nil {
		responderErro(w, http.StatusNotFound, err.Error())
		return
	}

	responderJSON(w, http.StatusOK, usuarioAtualizado)
}

func (h *UsuarioHandler) RemoverUsuario(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	id, err := strconv.Atoi(params["id"])
	if err != nil {
		responderErro(w, http.StatusBadRequest, "ID inválido")
		return
	}

	err = h.store.Remover(id)
	if err != nil {
		responderErro(w, http.StatusNotFound, err.Error())
		return
	}

	responderJSON(w, http.StatusOK, map[string]string{
		"mensagem": "Usuário removido com sucesso",
	})
}
