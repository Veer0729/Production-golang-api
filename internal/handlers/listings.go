package handlers

import (
	"database/sql" // for our *sql.DB connection
	"encoding/json" 
	"log"
	"net/http"
	"time"
)

type listing struct{
	ID 			string 		`json:"id"`
	Title 		string 		`json:"title"`
	Description string 		`json:"description"`
	Price 		string 		`json:"price"`
	City 		string 		`json:"city"`
	Created_at 	time.Time 	`json:"created_at"`
}

type listingHandler struct{
	db *sql.DB
}

func NewListingHandler(db *sql.DB) *listingHandler {
	return &listingHandler{
		db: db,
	}
}

func (lh listingHandler) List(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()

		rows, err:= lh.db.QueryContext(ctx, // opens a network connection to Postgres and starts streaming rows back.
			// db.Query = "borrow a connection + send SQL + stream results" all in one call.
			`SELECT id, title, description, prices, city, created_at
			FROM listings
			ORDER BY created_at DESC
			LIMIT 100`)
		if err != nil {
			log.Printf("db query error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return 
		}
		defer rows.Close() // defer means "run rows.Close() when this function exits" — whether you return normally, return early, or panic.
		// It returns the specific connection this query borrowed back to the pool, so the next request can reuse it.

		listings := []listing {}
		for rows.Next() {
			var l listing
			if err := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price,&l.City, &l.Created_at); err != nil {
				log.Printf("rows.scan: %v", err)
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}

			listings = append(listings, l)
		}

		if err := rows.Err(); err != nil {
			log.Printf("rows.err: %v", err)
			http.Error(w,"internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(listings)
}

// TO delete one of our listing
func  (lh listingHandler) Delete(w http.ResponseWriter, r *http.Request){
		ctx := r.Context()
		id := r.PathValue("id")

		_, err := lh.db.ExecContext(ctx,
			`DELETE FROM listings WHERE id = $1`, id)
			if err != nil {
				log.Printf("delete: %v", err)
				http.Error(w, "interal error", http.StatusInternalServerError)
				return 
			}

		w.WriteHeader(http.StatusNoContent)
}