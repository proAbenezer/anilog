package user

import (
	"context"
	"sync"
)

type MemoryRepository struct {
	mu sync.RWMutex
	user map[string]User
}


func NewMemoryRepository() *MemoryRepository{
	return &MemoryRepository{user: make(map[string]User)}
}

func (r *MemoryRepository) Create(_ context.Context, u User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.user[u.ID] = u 
	return nil
}

func (r *MemoryRepository) ByID(_ context.Context, id string)(User, error){
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.user[id]
	if !ok{
		return User{}, ErrUserNotFound
	}

	return u, nil
}
