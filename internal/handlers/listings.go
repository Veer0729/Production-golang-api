package handlers

import (
	"database/sql" // for our *sql.DB connection
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/Veer0729/olx_golang/internal/httpx"
	"github.com/Veer0729/olx_golang/internal/middleware"
)

// YWe use this struct in two places:
// Reading from the DB — rows.Scan(&l.ID, &l.Title, ...) stuffs each Postgres row into a listing struct.
// Sending JSON to the client — json.Encode(listings) converts the slice of structs into JSON using the json:"..." tags.
type listing struct{
	ID 			string 		`json:"id"`
	Title 		string 		`json:"title"`
	Description string 		`json:"description"`
	Price 		int64 		`json:"price"`
	City 		string 		`json:"city"`
	Created_at 	time.Time 	`json:"created_at"`
}

// The struct exists to be a "bag" that carries db into every method, because the HTTP handler signature doesn't let you pass it as a parameter.
type listingHandler struct{ //  handler object. It holds a pointer to the database connection pool. 
	db *sql.DB
	logger *slog.Logger
}

// We use NewListingHandler because the struct is private, and this function is the only public way to create it.
func NewListingHandler(db *sql.DB, logger *slog.Logger) *listingHandler {
	return &listingHandler{ // &x = "give the address of x" (so someone else can read/write it directly).
		db: db,
		logger: logger,
	}
}

func (lh listingHandler) List(w http.ResponseWriter, r *http.Request){
	// lh listingHandler: "This function belongs to a listingHandler. lh is the receiver
	ctx := r.Context() // A context is a "cancel signal." If the client disconnects or a timeout fires, ctx gets cancelled and your DB call stops immediately. It prevents wasted work.

		rows, err:= lh.db.QueryContext(ctx, // opens a network connection to Postgres and starts streaming rows back.
			// db.Query = "borrow a connection + send SQL + stream results" all in one call.
			`SELECT id, title, description, prices, city, created_at
			FROM listings
			ORDER BY created_at DESC
			LIMIT 100`)
		if err != nil {
			lh.logger.Error("listings query error", "err", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return 
		}
		defer rows.Close() // defer means "run rows.Close() when this function exits" — whether you return normally, return early, or panic.
		// It returns the specific connection this query borrowed back to the pool, so the next request can reuse it.

		listings := []listing {} // empty slice (list) to collect results
		for rows.Next() { // advance to next row; false when no more rows
			var l listing // make a blank struct
			// rows.Scan is like: "take the 6 columns from this row and stuff them into my 6 struct fields, in order."
			if err := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price,&l.City, &l.Created_at); err != nil {
				//           	^^^ the & means "put the value INTO this variable"
				lh.logger.Error("Row scan error", "err", err)
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			lh.logger.Info("Listings fetched", "total", len(listings))

			listings = append(listings, l) // add it to our list
		}

		if err := rows.Err(); err != nil {
			log.Printf("rows.err: %v", err)
			http.Error(w,"internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json") // tell client "this is JSON"
		w.WriteHeader(http.StatusOK) // status code 200
		_ = json.NewEncoder(w).Encode(listings)  // convert slice → JSON → write to response
		// The _ = means "I know this returns an error, but I'm ignoring it here"
}

// TO delete one of our listing
func  (lh listingHandler) Delete(w http.ResponseWriter, r *http.Request){
		ctx := r.Context()
		requestId := middleware.RequestIDFromContext(ctx) // ID "travels" from the middleware down to your methods
		id := r.PathValue("id") // r.PathValue("id") extracts the {id} from your route pattern

		_, err := lh.db.ExecContext(ctx, // ExecContext = run SQL that doesn't return rows (DELETE, INSERT, UPDATE).
			`DELETE FROM listings WHERE id = $1`, id) // $1 = a placeholder. The driver safely inserts id here → prevents SQL injection.
			if err != nil {
				lh.logger.Error("delete failed", "listing_id", id, "requestId", requestId, "err", err)
				// http.Error(w, "interal error", http.StatusInternalServerError)
				httpx.Error(w, http.StatusInternalServerError, "Somehting went wrong", httpx.CodeInternalServerError)
				return 
			}

		w.WriteHeader(http.StatusNoContent)
}

// my create api endpoint
// 1. Client sends POST /listings with JSON body
func (lh listingHandler) Create(w http.ResponseWriter, r *http.Request){
	ctx := r.Context() // A context is a "cancel signal." If the client disconnects or a timeout fires, ctx gets cancelled and your DB call stops immediately. It prevents wasted work.
	requestId := middleware.RequestIDFromContext(ctx) //  the UUID your middleware generated, pulled from the context. 
	// You'll use it in every log line so you can trace this request later.

	// 2. Read JSON → req struct
	var req CreateListingRequest // "Make an empty struct to hold the incoming data"
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { // "Read the JSON body from the client and stuff it into req"
		lh.logger.Error("failed to decode", "requestId", requestId, "err", err) // "If the JSON is malformed or missing → 400 Bad Request"
		httpx.Error(w, http.StatusBadRequest, "Invalid request body", httpx.CodeBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		var verr *ValidationError
		errors.As(err, &verr)
		httpx.ValidationError(w, http.StatusUnprocessableEntity, err.Error(), httpx.CodeUnprocessableEntity, verr.Field)
		return
	}

	// 3. INSERT into Postgres, get back id + title + created_at
	// "Run this SQL and expect one row back" (unlike Query which expects many)
	row := lh.db.QueryRowContext(ctx, `
	INSERT INTO listings(title, description, prices, city)
	VALUES ($1, $2, $3, $4)
	RETURNING id, title, created_at`, req.Title, req.Description, req.Price, req.City) // "After inserting, give me back the new row's id, title, and created_at"
	
	// 4. Scan into out struct

	var out CreateListingResponse
	if err := row.Scan(&out.ID, &out.Title, &out.Created_at); err != nil{ // "take the 3 columns from the returned row and put them into out"
		lh.logger.Error("failed to insert", "requestId", requestId, "err", err) // f it fails (DB down, constraint violation, etc.) → log it, send 500, stop.
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalServerError)
		return
	}

	// Log "listing_created"
	lh.logger.Info("listing_created", "requestId", requestId, "listing_id", out.ID) // Structured log: "a listing was created, here's which request and which ID."

	
	w.Header().Set("Content-Type", "application/json") // tell client "this is JSON"
		w.WriteHeader(http.StatusCreated) // status code 201
		_ = json.NewEncoder(w).Encode(out)  // convert slice → JSON → write to response
		// The _ = means "I know this returns an error, but I'm ignoring it here"
}