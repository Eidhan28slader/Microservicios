const express = require("express");
const { DatabaseSync } = require("node:sqlite");

const db = new DatabaseSync(process.env.DB_PATH || "products.db");

// Crear la tabla al arrancar
db.exec(`
  CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nombre TEXT,
    descripcion TEXT,
    precio REAL,
    stock INTEGER
  )
`);

const app = express();
app.use(express.json());

app.post("/products", (req, res) => {
  const { nombre, descripcion, precio, stock } = req.body;
  const r = db.prepare("INSERT INTO products (nombre, descripcion, precio, stock) VALUES (?, ?, ?, ?)")
    .run(nombre, descripcion, precio, stock);
  res.status(201).json(db.prepare("SELECT * FROM products WHERE id = ?").get(r.lastInsertRowid));
});

app.get("/products", (req, res) => {
  res.json(db.prepare("SELECT * FROM products").all());
});

app.get("/products/:id", (req, res) => {
  const p = db.prepare("SELECT * FROM products WHERE id = ?").get(req.params.id);
  if (!p) return res.status(404).json({ error: "Producto no encontrado" });
  res.json(p);
});

app.put("/products/:id", (req, res) => {
  const { nombre, descripcion, precio, stock } = req.body;
  db.prepare("UPDATE products SET nombre = ?, descripcion = ?, precio = ?, stock = ? WHERE id = ?")
    .run(nombre, descripcion, precio, stock, req.params.id);
  const p = db.prepare("SELECT * FROM products WHERE id = ?").get(req.params.id);
  if (!p) return res.status(404).json({ error: "Producto no encontrado" });
  res.json(p);
});

app.delete("/products/:id", (req, res) => {
  db.prepare("DELETE FROM products WHERE id = ?").run(req.params.id);
  res.json({ message: "Producto eliminado" });
});

app.listen(8003, () => console.log("products-api en el puerto 8003"));
