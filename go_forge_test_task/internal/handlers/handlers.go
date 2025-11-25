package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/Sugyk/go_forge_test_task/internal/models"
)

type UseCases interface {
	NumberAddUseCase(context.Context, int) ([]int, error)
}

type Handler struct {
	useCases UseCases
}

func NewHandler(usecases UseCases) *Handler {
	return &Handler{
		useCases: usecases,
	}
}

func (h *Handler) NumberAddHandler(w http.ResponseWriter, r *http.Request) {

	var req models.NumberAddRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	numbers, err := h.useCases.NumberAddUseCase(r.Context(), req.Value)
	if err != nil {
		log.Println("failed to add number:", err.Error())
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	resp := models.NumberAddResponse{
		Numbers: numbers,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("failed to encode JSON response", "error", err.Error())
	}
	log.Printf("added number %d", req.Value)
}
