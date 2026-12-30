package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"a3s/orchestrator/internal/store"
)

const (
	defaultListLimit  = 100
	maxListLimit      = 500
	defaultEventLimit = 200
)

type listPage[T any] struct {
	Items      []T    `json:"items"`
	Total      int    `json:"total"`
	Limit      int    `json:"limit"`
	NextCursor string `json:"nextCursor,omitempty"`
	HasMore    bool   `json:"hasMore"`
}

func newListPage[T any](items []T, total int, limit int, nextCursor string) listPage[T] {
	if items == nil {
		items = []T{}
	}
	return listPage[T]{
		Items:      items,
		Total:      total,
		Limit:      limit,
		NextCursor: nextCursor,
		HasMore:    nextCursor != "",
	}
}

func parseListLimit(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultListLimit, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxListLimit {
		return 0, false
	}
	return n, true
}

func parseEventLimit(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultEventLimit, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxListLimit {
		return 0, false
	}
	return n, true
}

func parseOptionalSeq(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func writePageError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, store.ErrInvalidCursor) {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "cursor is invalid")
		return true
	}
	writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
	return true
}
