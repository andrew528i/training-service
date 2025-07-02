# AFT Backend v2 - Технический паспорт

Оглавление

---

## Описание

**AFT Backend v2** — центральный микросервис антифишинговой платформы AFT второго поколения. Обеспечивает управление пользователями, тренировками, шаблонами и журналирование событий системы. Предоставляет REST API для взаимодействия с клиентскими приложениями.

## Архитектура

Основные компоненты сервиса:

- `Application Layer` — бизнес-логика приложения и use cases
- `Domain Layer` — доменные модели и бизнес-правила
- `Repository Layer` — слой доступа к данным
- `Transport Layer` — HTTP/REST API транспорт
- `Service Layer` — сервисный слой для интеграций
- `Config` — конфигурация приложения

Структура проекта:
- `internal/application` — бизнес-логика приложения
- `internal/domain` — доменные модели и сервисы
- `internal/repository` — слой доступа к данным
- `internal/transport` — HTTP/REST транспорт
- `internal/service` — сервисный слой
- `internal/config` — конфигурация приложения
- `internal/bootstrap` — инициализация приложения
- `pkg/api_client` — клиенты для внешних API

## Стек разработки

- **Язык программирования:** GoLang 1.24
- **Фреймворк:** Fiber v3
- **База данных:** PostgreSQL 16, ClickHouse 25.5
- **API:** REST
- **Документация API:** Swagger/OpenAPI
- **Миграции:** Goose v3
- **Логирование:** Zerolog
- **Тестирование:** Testify, Testcontainers

### Интеграции

- **PostgreSQL** — основное хранилище данных пользователей, тренировок, шаблонов
- **ClickHouse** — аналитические данные и метрики
- **LDAP** — внешняя аутентификация (опционально)
- **Shared модуль** — общие компоненты с другими сервисами платформы

## Установка и запуск

### Требования к окружению

- GoLang >= 1.24
- Docker и Docker Compose
- PostgreSQL >= 16
- ClickHouse >= 25.5 (опционально)

## Сборка (pipeline)

### Сервисы CI/CD

1. GitHub Actions
2. Jenkins (опционально)

### Контейнеризация

- `../docker-compose.yaml` — конфигурация для локальной разработки
- Dockerfile — образ для контейнеризации

**Лимиты ресурсов на приложение**

- CPU request - 100m
- CPU limit - 500m
- MEM request - 256MB
- MEM limit - 1GB

**Минимально рекомендованные для Kubernetes:**

```yaml
resources:
  requests:
    cpu: 100m
    memory: 256M
  limits:
    cpu: 500m
    memory: 1G
```

### Развёрнутые окружения (targets)

- **Production:** `https://xxx.aft.antph.local`
- **Staging:** `https://xxx.aft.antph.local`
- **Development:** Локальная среда с Docker Compose

### Типовой pipeline сборки приложения

1. Клонируйте репозиторий:
   ```bash
   git clone https://github.com/antiphish-team/antiphishing.git
   cd antiphishing/v2
   ```

2. Запустите инфраструктуру:
   ```bash
   docker-compose up -d postgres-backend clickhouse-backend
   ```

3. Настройте конфигурацию:
   ```bash
   cd backend
   cp config.local.yaml config.yaml
   # Отредактируйте config.yaml под ваше окружение
   ```

4. Установите зависимости и запустите:
   ```bash
   go mod tidy
   go run ./cmd/main.go
   ```

### Типовой pipeline тестирования приложения

```bash
cd v2/backend
go test ./...

# Запуск тестов с покрытием
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### Генерация API документации

```bash
cd v2
make swagger
```

## Переменные окружения (ENV)

| Переменная                        | Описание                                       | Значение по умолчанию          | Обязательная |
|-----------------------------------|------------------------------------------------|--------------------------------|--------------|
| **Основные настройки**            |
| `API_BASE_URL`                    | Базовый URL API                                | `http://localhost:8888/`       | Нет          |
| **Логирование**                   |
| `LOGGER_LEVEL`                    | Уровень логирования (debug, info, warn, error) | `info`                         | Нет          |
| **PostgreSQL**                    |
| `POSTGRES_HOST`                   | Хост PostgreSQL                                | `localhost`                    | Да           |
| `POSTGRES_PORT`                   | Порт PostgreSQL                                | `55432`                        | Да           |
| `POSTGRES_USERNAME`               | Пользователь PostgreSQL                        | `aft`                          | Да           |
| `POSTGRES_PASSWORD`               | Пароль PostgreSQL                              | -                              | Да           |
| `POSTGRES_DATABASE`               | База данных PostgreSQL                         | `aft`                          | Да           |
| `POSTGRES_SSL_MODE`               | Режим SSL                                      | `disable`                      | Нет          |
| `POSTGRES_MAX_CONNS`              | Максимум соединений                            | `25`                           | Нет          |
| `POSTGRES_MIN_CONNS`              | Минимум соединений                             | `5`                            | Нет          |
| `POSTGRES_MAX_CONN_LIFETIME`      | Время жизни соединения                         | `1h`                           | Нет          |
| `POSTGRES_MAX_CONN_IDLE_TIME`     | Время простоя соединения                       | `30m`                          | Нет          |
| `POSTGRES_HEALTH_CHECK_PERIOD`    | Период проверки здоровья                       | `1m`                           | Нет          |
| **ClickHouse**                    |
| `CLICKHOUSE_HOST`                 | Хост ClickHouse                                | `localhost`                    | Нет          |
| `CLICKHOUSE_PORT`                 | Порт ClickHouse                                | `59000`                        | Нет          |
| `CLICKHOUSE_USERNAME`             | Пользователь ClickHouse                        | `default`                      | Нет          |
| `CLICKHOUSE_PASSWORD`             | Пароль ClickHouse                              | -                              | Нет          |
| `CLICKHOUSE_DATABASE`             | База данных ClickHouse                         | `aft`                          | Нет          |
| `CLICKHOUSE_INSECURE_SKIP_VERIFY` | Пропустить проверку SSL                        | `false`                        | Нет          |
| `CLICKHOUSE_DIAL_TIMEOUT`         | Таймаут подключения                            | `30s`                          | Нет          |
| `CLICKHOUSE_MAX_OPEN_CONNS`       | Максимум открытых соединений                   | `10`                           | Нет          |
| `CLICKHOUSE_MAX_IDLE_CONNS`       | Максимум простаивающих соединений              | `5`                            | Нет          |
| `CLICKHOUSE_CONN_MAX_LIFETIME`    | Время жизни соединения                         | `1h`                           | Нет          |
| `CLICKHOUSE_BLOCK_BUFFER_SIZE`    | Размер буфера блоков                           | `10`                           | Нет          |
| **Сервис**                        |
| `SERVICE_JWT_SECRET`              | Секретный ключ для JWT                         | -                              | Да           |
| `SERVICE_TOKEN_LIFETIME`          | Время жизни токена                             | `8h`                           | Нет          |
| `SERVICE_REFRESH_TOKEN_LIFETIME`  | Время жизни refresh токена                     | `24h`                          | Нет          |
| `SERVICE_HOST`                    | Хост сервиса                                   | `0.0.0.0`                      | Нет          |
| `SERVICE_PORT`                    | Порт сервиса                                   | `8888`                         | Нет          |
| `SERVICE_STATIC_FILE_PATH`        | Путь к статическим файлам                      | `./static`                     | Нет          |
| `SERVICE_STATIC_BASE_URL`         | Базовый URL для статики                        | `http://localhost:8080/static` | Нет          |

**Пример конфигурации для Docker:**

```bash
# Backend environment
API_BASE_URL=http://localhost:8888/
LOGGER_LEVEL=info
POSTGRES_HOST=postgres-backend
POSTGRES_PORT=5432
POSTGRES_USERNAME=aft
POSTGRES_PASSWORD=your_secure_password
POSTGRES_DATABASE=aft
CLICKHOUSE_HOST=clickhouse-backend
CLICKHOUSE_PORT=9000
SERVICE_JWT_SECRET=your_jwt_secret_key
SERVICE_PORT=8888
```

## Документация API

API-документация доступна по следующему URL после запуска приложения:

- **Swagger UI:** `http://localhost:8888/swagger/`

### Генерация документации

```bash
cd v2
make swagger
```

## Миграции базы данных

```bash
cd v2/backend

# PostgreSQL миграции
goose -dir migration/postgres postgres "postgres://user:password@localhost:55432/aft" up

# ClickHouse миграции
goose -dir migration/clickhouse clickhouse "clickhouse://localhost:59000/aft" up
```

## Порты

| Сервис          | Порт  | Описание         |
|-----------------|-------|------------------|
| AFT Backend API | 8888  | HTTP REST API    |
| PostgreSQL      | 55432 | База данных      |
| ClickHouse      | 59000 | Аналитическая БД |

## Мониторинг и метрики

В настоящее время система мониторинга находится в разработке.

Планируется интеграция с:
- Prometheus — сбор метрик
- Grafana — визуализация метрик
- Health checks — проверка состояния сервиса

## Безопасность

- JWT аутентификация с настраиваемым временем жизни токенов
- Refresh токены для обновления сессий
- SSL/TLS соединения с базами данных (настраивается)
- LDAP интеграция для корпоративной аутентификации

## Контакты

- **Ответственное лицо:** Андрей Р.
- **Email:** arybalko@secureducation.ru
- **DevOps:** dshults@secureducation.ru
- **Репозиторий:** https://github.com/antiphish-team/antiphishing 
