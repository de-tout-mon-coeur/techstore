package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type Product struct {
	ID             int     `json:"id"`
	ProductName    string  `json:"product_name"`
	Manufacturer   string  `json:"manufacturer"`
	WarrantyMonths int     `json:"warranty_months"`
	Price          float64 `json:"price"`
}

func main() {
	pgHost := getEnv("PG_HOST", "localhost")
	pgPort := getEnv("PG_PORT", "5432")
	pgUser := getEnv("PG_USER", "myuser")
	pgPassword := getEnv("PG_PASSWORD", "mypassword")
	pgDB := getEnv("PG_DB", "myappdb")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		pgHost, pgPort, pgUser, pgPassword, pgDB)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}
	log.Println("Connected to PostgreSQL")

	r := gin.Default()
	r.StaticFile("/", "./web/index.html")
	r.Static("/static", "./web")

	api := r.Group("/api")
	{
		api.GET("/search", func(c *gin.Context) {
			field := c.DefaultQuery("field", "name")
			q := c.DefaultQuery("q", "")
			q = strings.TrimSpace(q)
			products, err := searchProducts(db, field, q)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, products)
		})
	}

	port := getEnv("PORT", "8080")
	log.Printf("Server running on http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func searchProducts(db *sql.DB, field, q string) ([]Product, error) {
	var where string
	arg := "%" + q + "%"

	switch field {
	case "name", "product", "product_name":
		where = "pn.name ILIKE $1"
	case "manufacturer", "maker":
		where = "m.name ILIKE $1"
	default:
		where = "pn.name ILIKE $1 OR m.name ILIKE $1"
	}

	sqlStr := `
SELECT p.id, pn.name, m.name, p.warranty_months, p.price
FROM products p
JOIN product_names pn ON p.product_name_id = pn.id
JOIN manufacturers m ON p.manufacturer_id = m.id
WHERE ` + where + `
ORDER BY p.id
LIMIT 100
`
	rows, err := db.Query(sqlStr, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.ProductName, &p.Manufacturer, &p.WarrantyMonths, &p.Price); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}