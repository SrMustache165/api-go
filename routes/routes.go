package routes

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/SrMustache165/api-go/handlers"
)

func ConfigurarRotas(usuarioHandler *handlers.UsuarioHandler) *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"mensagem":"API de usuários rodando"}`))
	}).Methods(http.MethodGet)

	api := router.PathPrefix("/api").Subrouter()

	api.HandleFunc("/usuarios", usuarioHandler.ListarUsuarios).Methods(http.MethodGet)
	api.HandleFunc("/usuarios/{id}", usuarioHandler.BuscarUsuario).Methods(http.MethodGet)
	api.HandleFunc("/usuarios", usuarioHandler.CriarUsuario).Methods(http.MethodPost)
	api.HandleFunc("/usuarios/{id}", usuarioHandler.AtualizarUsuario).Methods(http.MethodPut)
	api.HandleFunc("/usuarios/{id}", usuarioHandler.RemoverUsuario).Methods(http.MethodDelete)

	return router
}
