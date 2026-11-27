import os
import sqlite3
from flask import Flask, jsonify, request

DB_PATH = os.environ.get("DB_PATH", "users.db")

app = Flask(__name__)
app.json.ensure_ascii = False


def db():
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    return conn


# Crear la tabla al arrancar
with db() as conn:
    conn.execute("""
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            nombre TEXT,
            email TEXT,
            password TEXT
        )
    """)


@app.post("/users")
def crear():
    d = request.json
    with db() as conn:
        cur = conn.execute("INSERT INTO users (nombre, email, password) VALUES (?, ?, ?)",
                           (d["nombre"], d["email"], d["password"]))
        user = conn.execute("SELECT * FROM users WHERE id = ?", (cur.lastrowid,)).fetchone()
    return jsonify(dict(user)), 201


@app.get("/users")
def listar():
    with db() as conn:
        users = conn.execute("SELECT * FROM users").fetchall()
    return jsonify([dict(u) for u in users])


@app.get("/users/<int:id>")
def obtener(id):
    with db() as conn:
        user = conn.execute("SELECT * FROM users WHERE id = ?", (id,)).fetchone()
    if user is None:
        return jsonify({"error": "Usuario no encontrado"}), 404
    return jsonify(dict(user))


@app.put("/users/<int:id>")
def actualizar(id):
    d = request.json
    with db() as conn:
        conn.execute("UPDATE users SET nombre = ?, email = ?, password = ? WHERE id = ?",
                     (d["nombre"], d["email"], d["password"], id))
        user = conn.execute("SELECT * FROM users WHERE id = ?", (id,)).fetchone()
    if user is None:
        return jsonify({"error": "Usuario no encontrado"}), 404
    return jsonify(dict(user))


@app.delete("/users/<int:id>")
def eliminar(id):
    with db() as conn:
        conn.execute("DELETE FROM users WHERE id = ?", (id,))
    return jsonify({"message": "Usuario eliminado"})


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8000)
