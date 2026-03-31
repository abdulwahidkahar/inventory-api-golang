package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

type Product struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Stock     int       `json:"stock"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateProductRequest struct {
	Name  string  `json:"name"`
	Stock int     `json:"stock"`
	Price float64 `json:"price"`
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL)
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s — %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func getProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.Query("SELECT id, name, stock, price, created_at FROM products")
	if err != nil {
		log.Printf("Error querying products: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve products")
		return
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.Name, &p.Stock, &p.Price, &p.CreatedAt)
		if err != nil {
			log.Printf("Error scanning product: %v", err)
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve products")
			return
		}
		products = append(products, p)
	}

	writeJsonResponse(w, http.StatusOK, products)
}

func getProductByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")
	if id == "" {
		writeErrorResponse(w, http.StatusBadRequest, "ID is required")
		return
	}

	var product Product
	query := "SELECT id, name, stock, price, created_at FROM products WHERE id = $1"
	err := db.QueryRow(query, id).Scan(&product.ID, &product.Name, &product.Stock, &product.Price, &product.CreatedAt)

	if err == sql.ErrNoRows {
		writeErrorResponse(w, http.StatusNotFound, "Product not found")
		return
	} else if err != nil {
		log.Printf("Error querying product by ID: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve product")
		return
	}

	writeJsonResponse(w, http.StatusOK, product)
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req CreateProductRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if errMsg := validateCreateProductRequest(req); errMsg != "" {
		writeErrorResponse(w, http.StatusBadRequest, errMsg)
		return
	}

	query := `INSERT INTO products (name, stock, price) VALUES ($1, $2, $3) RETURNING id, created_at`
	var product Product
	err = db.QueryRow(query, req.Name, req.Stock, req.Price).Scan(&product.ID, &product.CreatedAt)
	if err != nil {
		log.Printf("Error inserting product: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to create product")
		return
	}

	product.Name = req.Name
	product.Stock = req.Stock
	product.Price = req.Price

	writeJsonResponse(w, http.StatusCreated, product)
}

func updateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")

	if id == "" {
		writeErrorResponse(w, http.StatusBadRequest, "ID is required")
		return
	}

	var req CreateProductRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.Name == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Name is required")
		return
	} else if req.Stock < 0 {
		writeErrorResponse(w, http.StatusBadRequest, "Stock must be non-negative")
		return
	} else if req.Price < 0 {
		writeErrorResponse(w, http.StatusBadRequest, "Price must be non-negative")
		return
	}

	query := `UPDATE products SET name = $1, stock = $2, price = $3 WHERE id = $4`
	result, err := db.Exec(query, req.Name, req.Stock, req.Price, id)
	if err != nil {
		log.Printf("Error updating product: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update product")
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update product")
		return
	}

	if rowsAffected == 0 {
		writeErrorResponse(w, http.StatusNotFound, "Product not found")
		return
	}

	writeJsonResponse(w, http.StatusOK, map[string]string{"message": "Product updated successfully"})
}

func deleteProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")
	if id == "" {
		writeErrorResponse(w, http.StatusBadRequest, "ID is required")
		return
	}

	query := `DELETE FROM products WHERE id = $1`
	result, err := db.Exec(query, id)
	if err != nil {
		log.Printf("Error deleting product: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	if rowsAffected == 0 {
		writeErrorResponse(w, http.StatusNotFound, "Product not found")
		return
	}

	writeJsonResponse(w, http.StatusOK, map[string]string{"message": "Product deleted successfully"})
}

func writeJsonResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	writeJsonResponse(w, statusCode, map[string]string{"error": message})
}

func productHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if r.URL.Query().Get("id") != "" {
			getProductByID(w, r)
		} else {
			getProducts(w, r)
		}
	case http.MethodPost:
		createProduct(w, r)
	case http.MethodPut:
		updateProduct(w, r)
	case http.MethodDelete:
		deleteProduct(w, r)
	default:
		writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func validateCreateProductRequest(req CreateProductRequest) string {
	if req.Name == "" {
		return "Name is required"
	}
	if req.Stock < 0 {
		return "Stock must be non-negative"
	}
	if req.Price < 0 {
		return "Price must be non-negative"
	}
	return ""
}

func main() {

	var err error
	connStr := "host=localhost port=5432 user=wahid dbname=postgres sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Gagal buka koneksi:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Gagal konek ke database:", err)
	}

	fmt.Println("Berhasil konek ke PostgreSQL!")

	server := &http.Server{
		Addr: ":8080",
	}

	log.Println("Server berjalan di http://localhost:8080")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	http.Handle("/products", loggingMiddleware(http.HandlerFunc(productHandler)))

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Gagal mulai server: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Gagal shutdown server: %v", err)
	}

	log.Println("Server stopped gracefully")
}
