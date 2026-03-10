Go Queue Microservice

Microservicio en Go para gestión de colas (queues) de tareas y procesamiento asíncrono. Ideal para sistemas que requieren trabajos en background, procesamiento distribuido y escalabilidad.

Características

Productor (Producer) y consumidor (Worker) separados.

Soporte para colas basadas en Redis.

Arquitectura simple y escalable.

Ejemplo de integración rápida con aplicaciones Go.

Estructura del Proyecto
cmd/
  producer/       # Código del productor de tareas
  worker/         # Código del consumidor de tareas
  api/            # API opcional para agregar tareas vía HTTP
internal/
  queue/          # Lógica de la cola y conexión a Redis
go.mod
go.sum
Requisitos

Go >= 1.21

Redis en ejecución (local o remoto)

Librería Redis: github.com/go-redis/redis/v9

# Ejecutar Worker
go run cmd/worker/main.go

# Insertar tareas de prueba en Redis
docker exec -it <container_id_redis> redis-cli
127.0.0.1:6379> LPUSH email_jobs "email1"
127.0.0.1:6379> LPUSH email_jobs "email2"
127.0.0.1:6379> LPUSH email_jobs "email3"
127.0.0.1:6379> LPUSH email_jobs "ok"
127.0.0.1:6379> LPUSH email_jobs "fail"