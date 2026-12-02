package middleware
// A middleware is a function that wraps your real handler. ⁠ It does something before (or after) the real handler runs, then hands off
// Every single request — whether it's GET /listings, DELETE /listings/{id}, or even a 404 for a bad path — goes through the middleware before it reaches your handler. 
// That's the whole point: it's a gate that every request must pass through.

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// It's a type-safe key so nobody else can accidentally overwrite or typo your context value. 
// The compiler catches mistakes at build time instead of them silently breaking at runtime.
type ctxKey int
const (
	requestIDKey ctxKey = iota
)

const (
	requestId = "X-Request-ID"
)



func RequestId(next http.Handler) http.Handler {
	// next http.Handler - "the handler I'm wrapping" (your mux, your real routes)
	// http.Handler (return) - "I'll give back a NEW handler that includes my logic + the original"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		   // http.HandlerFunc(...) - "turn this plain function into an http.Handler." 
		id := r.Header.Get(requestId) // Check if the client already sent an X-Request-ID header 
		if id == "" {
			id = uuid.NewString() // If they didn't, generate a random UUID
		}

		w.Header().Add(requestId, id) // Put the ID in the response header, so the client can see it too (useful for debugging)
		ctx := context.WithValue(r.Context(), requestIDKey, id) // Stash the ID inside the context so your handlers deeper in the chain can grab it later
		next.ServeHTTP(w, r.WithContext(ctx))
		// r.WithContext(ctx) = "give the handler a new request that has my context (with the ID) attached."
	})
}

// Go into the context bag, look up the value stored under requestIDKey.
func RequestIDFromContext(ctx context.Context) string {
	requestId := ctx.Value(requestIDKey).(string) // Go into the context bag, look up the value stored under requestIDKey.
	return requestId // Returns an interface{} (a "box" that could hold anything).
}