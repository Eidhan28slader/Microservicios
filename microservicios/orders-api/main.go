package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

type Order struct {
	ID       int     `json:"id"`
	Cliente  string  `json:"cliente"`
	Producto string  `json:"producto"`
	Cantidad int     `json:"cantidad"`
	Total    float64 `json:"total"`
	Estado   string  `json:"estado"`
	Fecha    string  `json:"fecha"`
}

var (
	db          *sql.DB
	usePostgres bool
)

func main() {
	dbHost := os.Getenv("DB_HOST")
	dbEngine := strings.ToLower(os.Getenv("DB_ENGINE"))
	usePostgres = dbEngine == "postgres" || dbHost != ""

	var err error
	if usePostgres {
		port := getEnvDefault("DB_PORT", "5432")
		dbName := getEnvDefault("DB_NAME", "orders_db")
		dbUser := getEnvDefault("DB_USER", "postgres")
		dbPass := os.Getenv("DB_PASSWORD")
		sslMode := getEnvDefault("DB_SSLMODE", "require")

		dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			dbHost, port, dbUser, dbPass, dbName, sslMode)
		db, err = sql.Open("postgres", dsn)
	} else {
		path := getEnvDefault("DB_PATH", "orders.db")
		db, err = sql.Open("sqlite", path)
	}
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	// Crear la tabla al arrancar
	if usePostgres {
		_, err = db.Exec(`CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			cliente TEXT,
			producto TEXT,
			cantidad INTEGER,
			total DOUBLE PRECISION,
			estado TEXT DEFAULT 'pendiente',
			fecha TEXT DEFAULT CURRENT_TIMESTAMP::TEXT
		)`)
	} else {
		_, err = db.Exec(`CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cliente TEXT,
			producto TEXT,
			cantidad INTEGER,
			total REAL,
			estado TEXT DEFAULT 'pendiente',
			fecha TEXT DEFAULT (datetime('now'))
		)`)
	}
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /health", health)
	http.HandleFunc("POST /orders", crear)
	http.HandleFunc("GET /orders", listar)
	http.HandleFunc("GET /orders/{id}", obtener)
	http.HandleFunc("PUT /orders/{id}", actualizarEstado)
	http.HandleFunc("DELETE /orders/{id}", eliminar)

	log.Printf("orders-api en el puerto 8002 (%s)", map[bool]string{true: "postgres", false: "sqlite"}[usePostgres])
	log.Fatal(http.ListenAndServe(":8002", nil))
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func rebind(query string) string {
	if !usePostgres {
		return query
	}
	var b strings.Builder
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&b, "$%d", idx)
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func health(w http.ResponseWriter, r *http.Request) {
	mode := "sqlite"
	if usePostgres {
		mode = "postgres"
	}
	responder(w, 200, map[string]string{"status": "ok", "db": mode})
}

func crear(w http.ResponseWriter, r *http.Request) {
	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		responder(w, 400, map[string]string{"error": err.Error()})
		return
	}

	var id int64
	if usePostgres {
		err := db.QueryRow(
			"INSERT INTO orders (cliente, producto, cantidad, total) VALUES ($1, $2, $3, $4) RETURNING id",
			o.Cliente, o.Producto, o.Cantidad, o.Total,
		).Scan(&id)
		if err != nil {
			responder(w, 500, map[string]string{"error": err.Error()})
			return
		}
	} else {
		res, err := db.Exec("INSERT INTO orders (cliente, producto, cantidad, total) VALUES (?, ?, ?, ?)",
			o.Cliente, o.Producto, o.Cantidad, o.Total)
		if err != nil {
			responder(w, 500, map[string]string{"error": err.Error()})
			return
		}
		id, _ = res.LastInsertId()
	}

	nuevo, err := buscar(id)
	if err != nil {
		responder(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responder(w, 201, nuevo)
}

func listar(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, cliente, producto, cantidad, total, estado, fecha FROM orders ORDER BY id")
	if err != nil {
		responder(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	lista := []Order{}
	for rows.Next() {
		var o Order
		rows.Scan(&o.ID, &o.Cliente, &o.Producto, &o.Cantidad, &o.Total, &o.Estado, &o.Fecha)
		lista = append(lista, o)
	}
	responder(w, 200, lista)
}

func obtener(w http.ResponseWriter, r *http.Request) {
	o, err := buscar(r.PathValue("id"))
	if err != nil {
		responder(w, 404, map[string]string{"error": "Pedido no encontrado"})
		return
	}
	responder(w, 200, o)
}

func actualizarEstado(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responder(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if _, err := db.Exec(rebind("UPDATE orders SET estado = ? WHERE id = ?"), datos.Estado, r.PathValue("id")); err != nil {
		responder(w, 500, map[string]string{"error": err.Error()})
		return
	}
	obtener(w, r)
}

func eliminar(w http.ResponseWriter, r *http.Request) {
	if _, err := db.Exec(rebind("DELETE FROM orders WHERE id = ?"), r.PathValue("id")); err != nil {
		responder(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responder(w, 200, map[string]string{"message": "Pedido eliminado"})
}

func buscar(id any) (Order, error) {
	var o Order
	err := db.QueryRow(rebind("SELECT id, cliente, producto, cantidad, total, estado, fecha FROM orders WHERE id = ?"), id).
		Scan(&o.ID, &o.Cliente, &o.Producto, &o.Cantidad, &o.Total, &o.Estado, &o.Fecha)
	return o, err
}

func responder(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
