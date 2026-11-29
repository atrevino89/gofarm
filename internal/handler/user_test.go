package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/atrevino89/gofarm/internal/domain"
)

type failingRepository struct {
	user domain.User
	err  error
}

func (r failingRepository) FindByID(id string) (domain.User, error) {
	return r.user, r.err
}

func (failingRepository) Save(user domain.User) error     { return nil }
func (failingRepository) FindAll() ([]domain.User, error) { return nil, nil }
func (failingRepository) UpdateByID(id string, user domain.User) (domain.User, error) {
	return domain.User{}, nil
}
func (failingRepository) DeleteByID(id string) error { return nil }

var _ domain.UserRepository = failingRepository{}

func TestGetUserByIDReturns500WhenRepositoryFails(t *testing.T) {
	repo := failingRepository{user: domain.User{}, err: errors.New("errrrr")}
	handler := NewUserHandler(repo)

	request := httptest.NewRequest(http.MethodGet, "/users/123", nil)
	recorder := httptest.NewRecorder()

	handler.GetUserByID(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf(
			"expected status code %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}

	expectedBody := "Something wrong happened\n"
	if recorder.Body.String() != expectedBody {
		t.Errorf(
			"expected message %q, got %q",
			expectedBody,
			recorder.Body.String(),
		)
	}
}

func TestGetUserByIDReturns404WhenUserIsNotFound(t *testing.T) {
	repo := failingRepository{user: domain.User{}, err: domain.ErrUserNotFound}
	handler := NewUserHandler(repo)

	request := httptest.NewRequest(http.MethodGet, "/users/123", nil)
	recorder := httptest.NewRecorder()

	handler.GetUserByID(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf(
			"expected status code %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}

	expectedBody := "No user found by given ID\n"
	if recorder.Body.String() != expectedBody {
		t.Errorf(
			"expected error message %q, got %q",
			expectedBody,
			recorder.Body.String(),
		)
	}
}

func TestGetUserByIDReturnsUserWhenFound(t *testing.T) {
	user := domain.User{
		ID:       "123",
		Name:     "Alan",
		Email:    "Trevino",
		Password: "whaever",
	}
	repo := failingRepository{user: user, err: nil}
	handler := NewUserHandler(repo)

	request := httptest.NewRequest(http.MethodGet, "/users/123", nil)
	recorder := httptest.NewRecorder()

	handler.GetUserByID(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf(
			"expected status code %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	var actual domain.User

	err := json.NewDecoder(recorder.Body).Decode(&actual)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if actual.ID != user.ID {
		t.Errorf(
			"expected ID %s and got %s",
			user.ID,
			actual.ID,
		)
	}

	if actual.Name != user.Name {
		t.Errorf(
			"expected Name %s and got %s",
			user.Name,
			actual.Name,
		)
	}
}
