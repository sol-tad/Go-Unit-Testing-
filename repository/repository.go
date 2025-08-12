package repository

import "github.com/example/cleanpost/entity"

// Repository defines the behavior we need from storage.
type Repository interface {
    Save(post *entity.Post) (*entity.Post, error)
    FindAll() ([]entity.Post, error)
}
// Repository defines the behavior we need from storage.
type Solomon interface {
    Name(post *entity.Post) (*entity.Post, error)
    Age() ([]entity.Post, error)
}
