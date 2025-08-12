package service

import (
	"testing"

	"github.com/example/cleanpost/entity"
	"github.com/example/cleanpost/mocks"
	"github.com/example/cleanpost/repository"
	"github.com/stretchr/testify/assert"
)

func TestFindAll(t *testing.T) {
    mockRepo := new(mocks.Repository)

    var identifier int64 = 1
    post := entity.Post{ID: identifier, Title: "A", Text: "B"}

    // Setup expectation: when FindAll is called, return slice with our post and nil error
    mockRepo.On("FindAll").Return([]entity.Post{post}, nil)

    svc := NewPostService(mockRepo)

    result, err := svc.FindAll()
    assert.Nil(t, err)

    // Verify the mock was called as expected
    mockRepo.AssertExpectations(t)

    // Data assertions
    assert.Equal(t, 1, len(result))
    assert.Equal(t, identifier, result[0].ID)
    assert.Equal(t, "A", result[0].Title)
    assert.Equal(t, "B", result[0].Text)
}

func TestCreate(t *testing.T) {
    mockRepo := new(repository.MockRepository)
    post := entity.Post{Title: "A", Text: "B"}

    // Expect Save to be called with any *entity.Post and return the post with an ID set.
    returned := post
    returned.ID = 10

    mockRepo.On("Save", &post).Return(&returned, nil)

    svc := NewPostService(mockRepo)

    res, err := svc.Create(&post)
    assert.Nil(t, err)

    mockRepo.AssertExpectations(t)

    // Note: check the ID greater than zero rather than NotNil (since int is not a pointer)
    assert.Greater(t, res.ID, int64(0))
    assert.Equal(t, "A", res.Title)
    assert.Equal(t, "B", res.Text)
}

func TestValidateCases(t *testing.T) {
    mockRepo := new(mocks.Repository)
    svc := NewPostService(mockRepo)

    cases := []struct {
        name    string
        input   *entity.Post
        wantErr string
    }{
        {"nil post", nil, "the post is empty"},
        {"empty title", &entity.Post{ID: 1, Title: "", Text: "B"}, "the post title is empty"},
        {"ok", &entity.Post{Title: "ok", Text: "x"}, ""},
    }

    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            err := svc.Validate(c.input)
            if c.wantErr == "" {
                assert.Nil(t, err)
            } else {
                assert.EqualError(t, err, c.wantErr)
            }
        })
    }
}
