package storage

import (
	"errors"
	"sync"

	"github.com/SrMustache165/api-go/models"
)

type MemoryStore struct {
	mu        sync.Mutex
	usuarios  map[int]models.Usuario
	proximoID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		usuarios:  make(map[int]models.Usuario),
		proximoID: 1,
	}
}

func (s *MemoryStore) ListarTodos() []models.Usuario {
	s.mu.Lock()
	defer s.mu.Unlock()

	lista := make([]models.Usuario, 0, len(s.usuarios))

	for _, usuario := range s.usuarios {
		lista = append(lista, usuario)
	}

	return lista
}

func (s *MemoryStore) BuscarPorID(id int) (models.Usuario, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	usuario, existe := s.usuarios[id]
	return usuario, existe
}

func (s *MemoryStore) Criar(usuario models.Usuario) models.Usuario {
	s.mu.Lock()
	defer s.mu.Unlock()

	usuario.ID = s.proximoID
	s.usuarios[usuario.ID] = usuario
	s.proximoID++

	return usuario
}

func (s *MemoryStore) Atualizar(id int, usuario models.Usuario) (models.Usuario, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, existe := s.usuarios[id]; !existe {
		return models.Usuario{}, errors.New("usuário não encontrado")
	}

	usuario.ID = id
	s.usuarios[id] = usuario

	return usuario, nil
}

func (s *MemoryStore) Remover(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, existe := s.usuarios[id]; !existe {
		return errors.New("usuário não encontrado")
	}

	delete(s.usuarios, id)

	return nil
}
