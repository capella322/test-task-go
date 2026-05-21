# API организационной структуры

Небольшой сервис на Go для работы с деревом подразделений и сотрудниками. Внутри обычный `net/http`, GORM для доступа к PostgreSQL и миграции через goose. Проект сделан модульно: HTTP-слой отдельно от бизнес-логики, модели отдельно от подключения к базе.

## Запуск

Нужен Docker и Docker Compose.

```bash
docker compose up --build
```

После старта API будет доступно на `http://localhost:8080`.

Compose поднимает PostgreSQL, применяет миграции goose и запускает приложение. Данные базы сохраняются в volume `postgres_data`.

## Проверка

```bash
go test ./...
```

В тестах используется `httptest`, `testify` и in-memory SQLite, чтобы быстро проверить HTTP-сценарии без отдельной тестовой базы.

## Основные эндпоинты

Создать подразделение:

```bash
curl -X POST http://localhost:8080/departments/ \
  -H "Content-Type: application/json" \
  -d '{"name":"Engineering","parent_id":null}'
```

Создать сотрудника:

```bash
curl -X POST http://localhost:8080/departments/1/employees/ \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Ada Lovelace","position":"Backend Engineer","hired_at":"2025-01-10"}'
```

Получить подразделение с деревом:

```bash
curl "http://localhost:8080/departments/1?depth=2&include_employees=true"
```

Обновить подразделение или перенести его:

```bash
curl -X PATCH http://localhost:8080/departments/2 \
  -H "Content-Type: application/json" \
  -d '{"name":"Platform","parent_id":1}'
```

Удалить каскадно:

```bash
curl -X DELETE "http://localhost:8080/departments/2?mode=cascade"
```

Удалить с переносом сотрудников:

```bash
curl -X DELETE "http://localhost:8080/departments/2?mode=reassign&reassign_to_department_id=1"
```

В режиме `reassign` сотрудники удаляемого подразделения переходят в `reassign_to_department_id`, а дочерние подразделения поднимаются на уровень родителя удаляемого подразделения. Если перенос создает конфликт или цикл, API вернет ошибку.

## Валидация и ограничения

Названия подразделений, ФИО и должности триммятся и должны быть длиной от 1 до 200 символов. Внутри одного родителя нельзя создать два подразделения с одинаковым названием. Переместить подразделение внутрь самого себя или своего поддерева нельзя: сервис вернет `409 Conflict`.

`GET /departments/{id}` поддерживает `depth` от `0` до `5`; по умолчанию глубина равна `1`. Параметр `include_employees` по умолчанию включен.

## Структура

```text
cmd/api              точка входа
internal/domain      GORM-модели
internal/http        маршруты, JSON, HTTP-ошибки
internal/service     бизнес-логика и транзакции
internal/storage     подключение к PostgreSQL
migrations           goose-миграции
```
