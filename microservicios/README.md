# Microservicios con APIs multilenguaje, SQLite y Docker

| API          | Lenguaje   | Puerto | Base de datos | Volumen         |
|--------------|------------|--------|---------------|-----------------|
| Users API    | Python     | 8000   | users.db      | users_data      |
| Auth API     | Java       | 8001   | auth.db       | auth_data       |
| Orders API   | Go         | 8002   | orders.db     | orders_data     |
| Products API | JavaScript | 8003   | products.db   | products_data   |

Cada API crea su base SQLite y sus tablas sola al arrancar, dentro de `/data`, que es su volumen propio.

## Ejecutar

```bash
docker compose up -d --build   # construir y levantar
docker compose ps              # ver estado de los contenedores
docker compose logs            # ver logs
docker compose stop            # detener
docker compose start           # volver a iniciar
docker compose down            # eliminar contenedores (los datos se quedan en los volúmenes)
```

> En Windows usa Git Bash para los comandos `curl`, o pruébalos en Postman.

## Endpoints

### Users API (8000)

```bash
curl -X POST http://localhost:8000/users -H "Content-Type: application/json" -d '{"nombre":"Ana","email":"ana@mail.com","password":"123"}'
curl http://localhost:8000/users
curl http://localhost:8000/users/1
curl -X PUT http://localhost:8000/users/1 -H "Content-Type: application/json" -d '{"nombre":"Ana López","email":"ana@mail.com","password":"123"}'
curl -X DELETE http://localhost:8000/users/1
```

### Auth API (8001)

Usuario de prueba: `admin` / `admin123`. Cada intento de login se guarda en la tabla `logins` de `auth.db`.

```bash
curl http://localhost:8001/health
curl -X POST http://localhost:8001/login -H "Content-Type: application/json" -d '{"username":"admin","password":"admin123"}'
curl -X POST http://localhost:8001/login -H "Content-Type: application/json" -d '{"username":"admin","password":"mala"}'
```

### Orders API (8002)

```bash
curl -X POST http://localhost:8002/orders -H "Content-Type: application/json" -d '{"cliente":"Ana","producto":"Laptop","cantidad":1,"total":899.99}'
curl http://localhost:8002/orders
curl http://localhost:8002/orders/1
curl -X PUT http://localhost:8002/orders/1 -H "Content-Type: application/json" -d '{"estado":"enviado"}'
curl -X DELETE http://localhost:8002/orders/1
```

### Products API (8003)

```bash
curl -X POST http://localhost:8003/products -H "Content-Type: application/json" -d '{"nombre":"Laptop","descripcion":"14 pulgadas","precio":899.99,"stock":10}'
curl http://localhost:8003/products
curl http://localhost:8003/products/1
curl -X PUT http://localhost:8003/products/1 -H "Content-Type: application/json" -d '{"nombre":"Laptop","descripcion":"14 pulgadas","precio":850,"stock":7}'
curl -X DELETE http://localhost:8003/products/1
```

## Probar la persistencia

```bash
curl -X POST http://localhost:8003/products -H "Content-Type: application/json" -d '{"nombre":"Teclado","descripcion":"USB","precio":25,"stock":5}'
docker compose down
docker compose up -d
curl http://localhost:8003/products   # el producto sigue ahí
```

Ojo: `docker compose down -v` sí borra los volúmenes y los datos.
