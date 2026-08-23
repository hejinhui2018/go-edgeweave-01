package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"edgeweave/internal/domain"
	"edgeweave/internal/storage"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

func writeDomainError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrAlreadyApplied):
		status = http.StatusConflict
	case errors.Is(err, domain.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, storage.ErrCorrupt), errors.Is(err, storage.ErrVersion):
		status = http.StatusInternalServerError
	}
	writeError(w, status, err.Error())
}

func fmtUint(value string, target *uint64) (bool, error) {
	if value == "" {
		return false, nil
	}
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return false, fmt.Errorf("invalid sequence: %w", err)
	}
	*target = parsed
	return true, nil
}
