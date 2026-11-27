package com.eidhan.auth;

import com.google.gson.Gson;
import com.google.gson.JsonObject;
import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;

import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.sql.*;
import java.util.Map;

public class AuthApi {

    static Gson gson = new Gson();
    static String dbUrl;

    public static void main(String[] args) throws Exception {
        String path = System.getenv().getOrDefault("DB_PATH", "auth.db");
        dbUrl = "jdbc:sqlite:" + path;

        // Crear las tablas al arrancar y un usuario de prueba
        try (Connection c = DriverManager.getConnection(dbUrl); Statement st = c.createStatement()) {
            st.execute("CREATE TABLE IF NOT EXISTS credenciales (username TEXT PRIMARY KEY, password TEXT)");
            st.execute("CREATE TABLE IF NOT EXISTS logins (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT, "
                    + "valido INTEGER, fecha TEXT DEFAULT (datetime('now')))");
            st.execute("INSERT OR IGNORE INTO credenciales VALUES ('admin', 'admin123')");
        }

        HttpServer server = HttpServer.create(new InetSocketAddress(8001), 0);
        server.createContext("/health", AuthApi::health);
        server.createContext("/login", AuthApi::login);
        server.start();
        System.out.println("auth-api en el puerto 8001");
    }

    // GET /health
    static void health(HttpExchange ex) throws java.io.IOException {
        responder(ex, 200, Map.of("status", "ok"));
    }

    // POST /login  {"username": "...", "password": "..."}
    static void login(HttpExchange ex) throws java.io.IOException {
        String body = new String(ex.getRequestBody().readAllBytes(), StandardCharsets.UTF_8);
        JsonObject datos = gson.fromJson(body, JsonObject.class);
        String username = datos.get("username").getAsString();
        String password = datos.get("password").getAsString();

        boolean valido = false;
        try (Connection c = DriverManager.getConnection(dbUrl)) {
            // Validar credenciales
            PreparedStatement ps = c.prepareStatement("SELECT * FROM credenciales WHERE username = ? AND password = ?");
            ps.setString(1, username);
            ps.setString(2, password);
            valido = ps.executeQuery().next();

            // Guardar el registro del intento de login
            PreparedStatement log = c.prepareStatement("INSERT INTO logins (username, valido) VALUES (?, ?)");
            log.setString(1, username);
            log.setInt(2, valido ? 1 : 0);
            log.executeUpdate();
        } catch (SQLException e) {
            responder(ex, 500, Map.of("error", e.getMessage()));
            return;
        }

        if (valido) {
            responder(ex, 200, Map.of("valido", true, "mensaje", "Credenciales válidas"));
        } else {
            responder(ex, 401, Map.of("valido", false, "mensaje", "Credenciales inválidas"));
        }
    }

    static void responder(HttpExchange ex, int status, Object data) throws java.io.IOException {
        byte[] bytes = gson.toJson(data).getBytes(StandardCharsets.UTF_8);
        ex.getResponseHeaders().set("Content-Type", "application/json; charset=utf-8");
        ex.sendResponseHeaders(status, bytes.length);
        try (OutputStream os = ex.getResponseBody()) {
            os.write(bytes);
        }
    }
}
