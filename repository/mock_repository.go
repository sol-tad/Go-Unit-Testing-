package repository

import (
    "github.com/example/cleanpost/entity"
    "github.com/stretchr/testify/mock"
)

// MockRepository is a manual mock implementation of the Repository interface
// using testify/mock. It must define the methods of the interface so it
// satisfies the interface at compile time.
type MockRepository struct {
    mock.Mock
}

func (m *MockRepository) Save(post *entity.Post) (*entity.Post, error) {
    args := m.Called(post)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*entity.Post), args.Error(1)
}

func (m *MockRepository) FindAll() ([]entity.Post, error) {
    args := m.Called()
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).([]entity.Post), args.Error(1)
}
