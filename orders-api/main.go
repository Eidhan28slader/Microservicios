package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"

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

var db *sql.DB

func main() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "orders.db"
	}
	db, _ = sql.Open("sqlite", path)

	// Crear la tabla al arrancar
	db.Exec(`CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cliente TEXT,
		producto TEXT,
		cantidad INTEGER,
		total REAL,
		estado TEXT DEFAULT 'pendiente',
		fecha TEXT DEFAULT (datetime('now'))
	)`)

	http.HandleFunc("POST /orders", crear)
	http.HandleFunc("GET /orders", listar)
	http.HandleFunc("GET /orders/{id}", obtener)
	http.HandleFunc("PUT /orders/{id}", actualizarEstado)
	http.HandleFunc("DELETE /orders/{id}", eliminar)

	http.ListenAndServe(":8002", nil)
}

func crear(w http.ResponseWriter, r *http.Request) {
	var o Order
	json.NewDecoder(r.Body).Decode(&o)
	res, _ := db.Exec("INSERT INTO orders (cliente, producto, cantidad, total) VALUES (?, ?, ?, ?)",
		o.Cliente, o.Producto, o.Cantidad, o.Total)
	id, _ := res.LastInsertId()
	nuevo, _ := buscar(id)
	responder(w, 201, nuevo)
}

func listar(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT id, cliente, producto, cantidad, total, estado, fecha FROM orders")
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
	json.NewDecoder(r.Body).Decode(&datos)
	db.Exec("UPDATE orders SET estado = ? WHERE id = ?", datos.Estado, r.PathValue("id"))
	obtener(w, r)
}

func eliminar(w http.ResponseWriter, r *http.Request) {
	db.Exec("DELETE FROM orders WHERE id = ?", r.PathValue("id"))
	responder(w, 200, map[string]string{"message": "Pedido eliminado"})
}

func buscar(id any) (Order, error) {
	var o Order
	err := db.QueryRow("SELECT id, cliente, producto, cantidad, total, estado, fecha FROM orders WHERE id = ?", id).
		Scan(&o.ID, &o.Cliente, &o.Producto, &o.Cantidad, &o.Total, &o.Estado, &o.Fecha)
	return o, err
}

func responder(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
