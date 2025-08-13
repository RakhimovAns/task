# Tasks API (Go, stdlib only)

REST API для управления задачами с **асинхронным логированием через канал** и **graceful shutdown**.  
Реализовано без сторонних библиотек, только стандартная библиотека.

## Возможности
- `GET /tasks` — список задач, поддерживает фильтр `?status=todo|doing|done`
- `GET /tasks/{id}` — получить задачу по ID
- `POST /tasks` — создать задачу (`{ "title": "...", "status": "todo|doing|done" }`, статус необязателен)

________

## Сборка и запуск
```bash
# из корня проекта
go run cmd/app/main.go
# сервер слушает :8080
```

Остановка: `Ctrl+C` — сервер корректно завершит работу (graceful shutdown) и дренирует лог-канал.

## Примеры запросов (curl)
```bash
# создать
curl -s -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Write tests","status":"todo"}' | jq

# список всех
curl -s http://localhost:8080/tasks | jq

# список со статусом
curl -s 'http://localhost:8080/tasks?status=todo' | jq

# получить по id
curl -s http://localhost:8080/tasks/1 | jq
```

## Заметки по логированию
- Логи пишутся асинхронно в stdout в формате JSON (минимальная реализация).
- Канал буферизован (256). При переполнении сообщения **сбрасываются**, чтобы не блокировать обработку запросов.

## Требования среды
- Go 1.24+

