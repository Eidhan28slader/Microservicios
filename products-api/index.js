const express = require("express");
const { DatabaseSync } = require("node:sqlite");
const { Pool } = require("pg");

const dbHost = process.env.DB_HOST || "";
const usePostgres =
  (process.env.DB_ENGINE || "").toLowerCase() === "postgres" || dbHost !== "";

let sqliteDb = null;
let pgPool = null;

if (usePostgres) {
  pgPool = new Pool({
    host: dbHost,
    port: Number(process.env.DB_PORT || 5432),
    database: process.env.DB_NAME || "products_db",
    user: process.env.DB_USER || "postgres",
    password: process.env.DB_PASSWORD || "",
    ssl: process.env.DB_SSL === "false" ? false : { rejectUnauthorized: false },
  });
} else {
  sqliteDb = new DatabaseSync(process.env.DB_PATH || "products.db");
}

async function initDb() {
  if (usePostgres) {
    await pgPool.query(`
      CREATE TABLE IF NOT EXISTS products (
        id SERIAL PRIMARY KEY,
        nombre TEXT,
        descripcion TEXT,
        precio DOUBLE PRECISION,
        stock INTEGER
      )
    `);
  } else {
    sqliteDb.exec(`
      CREATE TABLE IF NOT EXISTS products (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        nombre TEXT,
        descripcion TEXT,
        precio REAL,
        stock INTEGER
      )
    `);
  }
}

async function createProduct(nombre, descripcion, precio, stock) {
  if (usePostgres) {
    const res = await pgPool.query(
      "INSERT INTO products (nombre, descripcion, precio, stock) VALUES ($1, $2, $3, $4) RETURNING *",
      [nombre, descripcion, precio, stock]
    );
    return res.rows[0];
  }
  const r = sqliteDb
    .prepare("INSERT INTO products (nombre, descripcion, precio, stock) VALUES (?, ?, ?, ?)")
    .run(nombre, descripcion, precio, stock);
  return sqliteDb.prepare("SELECT * FROM products WHERE id = ?").get(r.lastInsertRowid);
}

async function listProducts() {
  if (usePostgres) {
    const res = await pgPool.query("SELECT * FROM products ORDER BY id");
    return res.rows;
  }
  return sqliteDb.prepare("SELECT * FROM products ORDER BY id").all();
}

async function getProduct(id) {
  if (usePostgres) {
    const res = await pgPool.query("SELECT * FROM products WHERE id = $1", [id]);
    return res.rows[0] || null;
  }
  return sqliteDb.prepare("SELECT * FROM products WHERE id = ?").get(id) || null;
}

async function updateProduct(id, nombre, descripcion, precio, stock) {
  if (usePostgres) {
    const res = await pgPool.query(
      "UPDATE products SET nombre = $1, descripcion = $2, precio = $3, stock = $4 WHERE id = $5 RETURNING *",
      [nombre, descripcion, precio, stock, id]
    );
    return res.rows[0] || null;
  }
  sqliteDb
    .prepare("UPDATE products SET nombre = ?, descripcion = ?, precio = ?, stock = ? WHERE id = ?")
    .run(nombre, descripcion, precio, stock, id);
  return sqliteDb.prepare("SELECT * FROM products WHERE id = ?").get(id) || null;
}

async function deleteProduct(id) {
  if (usePostgres) {
    await pgPool.query("DELETE FROM products WHERE id = $1", [id]);
    return;
  }
  sqliteDb.prepare("DELETE FROM products WHERE id = ?").run(id);
}

const app = express();
app.use(express.json());

app.get("/health", (req, res) => {
  res.json({ status: "ok", db: usePostgres ? "postgres" : "sqlite" });
});

app.post("/products", async (req, res) => {
  try {
    const { nombre, descripcion, precio, stock } = req.body;
    const p = await createProduct(nombre, descripcion, precio, stock);
    res.status(201).json(p);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.get("/products", async (req, res) => {
  try {
    res.json(await listProducts());
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.get("/products/:id", async (req, res) => {
  try {
    const p = await getProduct(req.params.id);
    if (!p) return res.status(404).json({ error: "Producto no encontrado" });
    res.json(p);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.put("/products/:id", async (req, res) => {
  try {
    const { nombre, descripcion, precio, stock } = req.body;
    const p = await updateProduct(req.params.id, nombre, descripcion, precio, stock);
    if (!p) return res.status(404).json({ error: "Producto no encontrado" });
    res.json(p);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.delete("/products/:id", async (req, res) => {
  try {
    await deleteProduct(req.params.id);
    res.json({ message: "Producto eliminado" });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

initDb()
  .then(() => {
    app.listen(8003, () =>
      console.log(`products-api en el puerto 8003 (${usePostgres ? "postgres" : "sqlite"})`)
    );
  })
  .catch((err) => {
    console.error("Error inicializando BD:", err);
    process.exit(1);
  });
