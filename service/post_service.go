package service

import (
    "errors"
    "strings"

    "github.com/example/cleanpost/entity"
    "github.com/example/cleanpost/repository"
)

type PostService struct {
    repo repository.Repository
}

func NewPostService(r repository.Repository) *PostService {
    return &PostService{repo: r}
}

func (s *PostService) FindAll() ([]entity.Post, error) {
    if s.repo == nil {
        return nil, errors.New("repository not set")
    }
    return s.repo.FindAll()
}

func (s *PostService) Create(p *entity.Post) (*entity.Post, error) {
    if err := s.Validate(p); err != nil {
        return nil, err
    }
    return s.repo.Save(p)
}

func (s *PostService) Validate(p *entity.Post) error {
    if p == nil {
        return errors.New("the post is empty")
    }
    if strings.TrimSpace(p.Title) == "" {
        return errors.New("the post title is empty")
    }
    return nil
}
