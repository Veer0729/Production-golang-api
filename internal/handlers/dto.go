package handlers

// DTO = Data Transfer Object. These structs define exactly what your API accepts (request) and returns (response) — nothing more, nothing less.

import (
	"fmt"
	"strings"
	"time"
)

type CreateListingRequest struct { // Only what the client sends (no id, no created_at — the DB generates those)
	Title 		string 		`json:"title"`
	Description string 		`json:"description"`
	Price 		int64 		`json:"price"`
	City 		string 		`json:"city"`
}

type CreateListingResponse struct { // Only what the client needs back (id, title, created_at — not description/price/city again)
	ID 			string 		`json:"id"`
	Title 		string 		`json:"title"`
	Created_at 	time.Time 	`json:"created_at"`
}

type ValidationError struct {
	Field string
	Msg string
}

func (e *ValidationError) Error() string{
	return fmt.Sprintf("%s: %s", e.Field, e.Msg)
}

func (req CreateListingRequest) Validate() error {
	if strings.TrimSpace(req.Title) == "" {
		return &ValidationError{Field: "title", Msg: "must not be empty"}
	}
	return nil
}