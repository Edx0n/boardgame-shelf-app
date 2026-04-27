package store

import (
	"sync"
	"github.com/Edx0n/boardgame-shelf-app/internal/models"
)

type Store struct {
	mu    sync.RWMutex
	games map[string]models.Game
}

func New() *Store {
	return &Store{
		games: map[string]models.Game{
			"1": {ID: "1", Title: "Catan", PlayCount: 12, TotalHours: 18.5, LastWinner: "Alice"},
			"2": {ID: "2", Title: "Terraforming Mars", PlayCount: 5, TotalHours: 15.0, LastWinner: "Bob"},
		},
	}
}

func (s *Store) List() []models.Game {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]models.Game, 0, len(s.games))
	for _, g := range s.games { list = append(list, g) }
	return list
}

func (s *Store) Get(id string) (models.Game, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	g, ok := s.games[id]
	return g, ok
}

func (s *Store) Save(g models.Game) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.games[g.ID] = g
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.games, id)
}