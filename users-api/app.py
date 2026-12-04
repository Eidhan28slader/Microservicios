import os
import sqlite3
from contextlib import contextmanager
from flask import Flask, jsonify, request

DB_PATH = os.environ.get("DB_PATH", "users.db")
DB_HOST = os.environ.get("DB_HOST", "")
USE_POSTGRES = os.environ.get("DB_ENGINE", "").lower() == "postgres" or bool(DB_HOST)

if USE_POSTGRES:
    import psycopg2
    from psycopg2.extras import RealDictCursor

app = Flask(__name__)
app.json.ensure_ascii = False
PH = "%s" if USE_POSTGRES else "?"


@contextmanager
def db():
    if USE_POSTGRES:
        conn = psycopg2.connect(
            host=DB_HOST,
            port=int(os.environ.get("DB_PORT", "5432")),
            dbname=os.environ.get("DB_NAME", "users_db"),
            user=os.environ.get("DB_USER", "postgres"),
            password=os.environ.get("DB_PASSWORD", ""),
            sslmode=os.environ.get("DB_SSLMODE", "require"),
            cursor_factory=RealDictCursor,
        )
        try:
            yield conn
            conn.commit()
        except Exception:
            conn.rollback()
            raise
        finally:
            conn.close()
    else:
        conn = sqlite3.connect(DB_PATH)
        conn.row_factory = sqlite3.Row
        try:
            yield conn
            conn.commit()
        except Exception:
            conn.rollback()
            raise
        finally:
            conn.close()


def execute_query(conn, sql, params=()):
    if USE_POSTGRES:
        cur = conn.cursor()
        cur.execute(sql, params)
        return cur
    return conn.execute(sql, params)


def init_db():
    ddl = (
        """
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            nombre TEXT,
            email TEXT,
            password TEXT
        )
        """
        if USE_POSTGRES
        else """
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            nombre TEXT,
            email TEXT,
            password TEXT
        )
        """
    )
    with db() as conn:
        execute_query(conn, ddl)


init_db()


@app.get("/health")
def health():
    return jsonify({"status": "ok", "db": "postgres" if USE_POSTGRES else "sqlite"})


@app.post("/users")
def crear():
    d = request.json
    with db() as conn:
        if USE_POSTGRES:
            cur = execute_query(
                conn,
                "INSERT INTO users (nombre, email, password) VALUES (%s, %s, %s) RETURNING *",
                (d["nombre"], d["email"], d["password"]),
            )
            user = cur.fetchone()
        else:
            cur = execute_query(
                conn,
                "INSERT INTO users (nombre, email, password) VALUES (?, ?, ?)",
                (d["nombre"], d["email"], d["password"]),
            )
            user = execute_query(conn, "SELECT * FROM users WHERE id = ?", (cur.lastrowid,)).fetchone()
    return jsonify(dict(user)), 201


@app.get("/users")
def listar():
    with db() as conn:
        users = execute_query(conn, "SELECT * FROM users ORDER BY id").fetchall()
    return jsonify([dict(u) for u in users])


@app.get("/users/<int:id>")
def obtener(id):
    with db() as conn:
        user = execute_query(conn, f"SELECT * FROM users WHERE id = {PH}", (id,)).fetchone()
    if user is None:
        return jsonify({"error": "Usuario no encontrado"}), 404
    return jsonify(dict(user))


@app.put("/users/<int:id>")
def actualizar(id):
    d = request.json
    with db() as conn:
        execute_query(
            conn,
            f"UPDATE users SET nombre = {PH}, email = {PH}, password = {PH} WHERE id = {PH}",
            (d["nombre"], d["email"], d["password"], id),
        )
        user = execute_query(conn, f"SELECT * FROM users WHERE id = {PH}", (id,)).fetchone()
    if user is None:
        return jsonify({"error": "Usuario no encontrado"}), 404
    return jsonify(dict(user))


@app.delete("/users/<int:id>")
def eliminar(id):
    with db() as conn:
        execute_query(conn, f"DELETE FROM users WHERE id = {PH}", (id,))
    return jsonify({"message": "Usuario eliminado"})


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8000)
