# Events Calendar Service

Сервис для управления событиями с напоминаниями, архивацией и веб-интерфейсом.

## Возможности

- Создание и управление пользователями
- Создание, редактирование, удаление событий
- Просмотр событий за день, неделю, месяц
- Автоматические напоминания за 24 часа до события
- Автоматическая архивация старых событий
- Асинхронное логирование
- Веб-интерфейс для удобной работы
- REST API для интеграции

## Установка и запуск

### Требования
- Go 1.21+
- PostgreSQL 12+
- Git

### 1. Клонирование репозитория
```bash
git clone github.com/veylin2175/eventsCalendar
cd eventsCalendar
```

### 2. Настройка базы данных
```bash
# Создание базы данных
createdb events_calendar

# Или через psql
psql -c "CREATE DATABASE events_calendar;"
```

### 3. Настройка конфигурации
Создайте файл `config/local.yml` и вставьте свой пароль для подключения к PostgreSQL:
```yaml
env: "local"

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "your_password"
  dbname: "events_calendar"
  sslmode: "disable"

http_server:
  address: "localhost:8080"
  timeout: 4s
  idle_timeout: 60s
```

### 4. Установка переменных окружения
Установите переменную окружения `CONFIG_PATH=./config/local.yml`

### 5. Запуск миграций
```bash
go run cmd/migrator/main.go
```

### 6. Запуск сервера
```bash
go run cmd/eventsCalendar/main.go
```

## Веб-интерфейс

После запуска сервера откройте в браузере:
```
http://localhost:8080
```

### Использование веб-интерфейса:
1. **Создайте пользователя** - нажмите "Создать пользователя"
2. **Запомните User ID** - он сохранится в localStorage
3. **Создавайте события** - используйте форму создания
4. **Просматривайте события** - используйте фильтры и выбор даты

## API Endpoints

### Пользователи
- `POST /create_user` - Создание пользователя
  ```json
  {}
  ```
  Response:
  ```json
  {"status":"OK","user_id":1}
  ```

### События
- `POST /create_event` - Создание события
  ```json
  {
    "user_id": 1,
    "date": "2024-12-25",
    "text": "Рождество"
  }
  ```

- `POST /update_event` - Обновление события
  ```json
  {
    "user_id": 1,
    "event_id": 1,
    "date": "2024-12-25",
    "text": "Обновленное описание"
  }
  ```

- `POST /delete_event` - Удаление события
  ```json
  {
    "user_id": 1,
    "event_id": 1
  }
  ```

### Получение событий
- `GET /events_for_day?user_id=1&date=2024-12-25` - События за день
- `GET /events_for_week?user_id=1&date=2024-12-25` - События за неделю
- `GET /events_for_month?user_id=1&date=2024-12-25` - События за месяц

## Архитектура

### Структура проекта
```
eventsCalendar/
├── cmd/
│   └── eventsCalendar/
│       └── main.go
│   └── migrator/
│       └── main.go
├── config/
│   └── local.yml
├── internal/
│   ├── config/
│   ├── http-server/
│   │   ├── handlers/
│   │   └── middleware/
│   ├── lib/
│   │   ├── api/
│   │   ├── logger/
│   ├── models/
│   ├── storage/
│   │   └── postgres/
│   └── worker/
├── migrations/
│   └── 000001_init.up.sql
│   ├── 000001_init.down.sql
│   ├── 000002_add_indexes.up.sql
│   └── 000002_add_indexes.down.sql
├── static/
│   ├── index.html
│   ├── style.css
│   └── script.js
└── tests/
    └── eventsCalendar_test.go
```

### Компоненты системы

1. **HTTP Server** - обработка REST API запросов
2. **Storage Layer** - работа с PostgreSQL
3. **Worker System** - фоновые процессы:
    - Напоминания о событиях
    - Архивация старых событий
4. **Async Logger** - асинхронная система логирования
5. **Web UI** - веб-интерфейс на HTML/CSS/JS

## Конфигурация

### Переменные окружения
```bash
export CONFIG_PATH=config/local.yml
```

### Параметры конфигурации
- `env` - окружение (local, dev, prod)
- `database` - настройки PostgreSQL
- `http_server` - настройки HTTP сервера

## Тестирование

### Запуск тестов
```bash
# Unit тесты
go test ./... -v

# Интеграционные тесты
go test ./tests/... -v
```

### Примеры тестовых запросов
```bash
# Создание пользователя
curl -X POST http://localhost:8080/create_user -d '{}'

# Создание события
curl -X POST http://localhost:8080/create_event -d '{
  "user_id": 1,
  "date": "2024-12-25",
  "text": "Тестовое событие"
}'

# Получение событий
curl "http://localhost:8080/events_for_day?user_id=1&date=2024-12-25"
```