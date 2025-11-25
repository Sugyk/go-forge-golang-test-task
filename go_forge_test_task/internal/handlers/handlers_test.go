package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Sugyk/go_forge_test_task/internal/models"
)

// ---- mock ----

type mockUseCases struct {
	numberAddFunc func(ctx context.Context, n int) ([]int, error)
}

func (m *mockUseCases) NumberAddUseCase(ctx context.Context, n int) ([]int, error) {
	return m.numberAddFunc(ctx, n)
}

// ---- tests ----

func TestNumberAddHandler_Success(t *testing.T) {
	mock := &mockUseCases{
		numberAddFunc: func(ctx context.Context, n int) ([]int, error) {
			return []int{1, 2, 3, 4}, nil
		},
	}

	h := NewHandler(mock)

	body := []byte(`{"number":4}`)
	req := httptest.NewRequest(http.MethodPost, "/numbers", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	h.NumberAddHandler(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var out models.NumberAddResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode error: %v", err)
	}

	if len(out.Numbers) != 4 {
		t.Fatalf("expected 4 numbers, got %d", len(out.Numbers))
	}
}

func TestNumberAddHandler_BadJSON(t *testing.T) {
	mock := &mockUseCases{}
	h := NewHandler(mock)

	body := []byte(`{"number":`)
	req := httptest.NewRequest(http.MethodPost, "/numbers", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	h.NumberAddHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestNumberAddHandler_UseCaseError(t *testing.T) {
	mock := &mockUseCases{
		numberAddFunc: func(ctx context.Context, n int) ([]int, error) {
			return nil, errors.New("db error")
		},
	}

	h := NewHandler(mock)

	body := []byte(`{"number":10}`)
	req := httptest.NewRequest(http.MethodPost, "/numbers", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	h.NumberAddHandler(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}
