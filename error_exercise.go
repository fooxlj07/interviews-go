package main

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrNotFound = errors.New("not found")

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

type productRepository struct {
	db map[int]string
}

func (r *productRepository) find(id int) (string, error) {
	p, ok := r.db[id]
	if !ok {
		return "", fmt.Errorf("product %d: %w", id, ErrNotFound)
	}
	return p, nil
}

func parseID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid id %q: %w", s, err)
	}
	if id <= 0 {
		return 0, &ValidationError{Field: "id", Message: "must be positive"}
	}
	return id, nil
}

func getProduct(repo *productRepository, rawID string) (string, error) {
	id, err := parseID(rawID)
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			return "", fmt.Errorf("bad request: %w", err)
		}
		return "", err
	}

	product, err := repo.find(id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", fmt.Errorf("product %d: %w", id, ErrNotFound)
		}
		return "", err
	}
	return product, nil
}
