# AFT License v2 - Технический паспорт

Оглавление

---

## Описание

**AFT License v2** — специализированный микросервис для управления лицензиями антифишинговой платформы AFT. Обеспечивает выпуск, проверку, валидацию и управление лицензиями системы. Предоставляет REST API для интеграции с другими компонентами платформы.

## Архитектура

Основные компоненты сервиса:

- `License Management` — выпуск и управление лицензиями
- `License Validation` — проверка действительности лицензий
- `API Layer` — REST API для работы с лицензиями
- `Config` — конфигурация приложения
- `Bootstrap` — инициализация сервиса

Структура проекта:
- `internal/bootstrap` — инициализация приложения
- `internal/config` — конфигурация
- `internal/transport` — HTTP/REST транспорт
- `pkg/api_client` — клиенты для внешних API
- `migration/` — миграции баз данных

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

- **PostgreSQL** — хранение данных лицензий
- **ClickHouse** — аналитика использования лицензий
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

- CPU request - 50m
- CPU limit - 200m
- MEM request - 128MB
- MEM limit - 512MB

**Минимально рекомендованные для Kubernetes:**

```yaml
resources:
  requests:
    cpu: 50m
    memory: 128M
  limits:
    cpu: 200m
    memory: 512M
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
   docker-compose up -d postgres-license clickhouse-license
   ```

3. Настройте конфигурацию:
   ```bash
   cd license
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
cd v2/license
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
| `API_BASE_URL`                    | Базовый URL API                                | `http://localhost:7777/`       | Нет          |
| **Логирование**                   |
| `LOGGER_LEVEL`                    | Уровень логирования (debug, info, warn, error) | `info`                         | Нет          |
| **PostgreSQL**                    |
| `POSTGRES_HOST`                   | Хост PostgreSQL                                | `localhost`                    | Да           |
| `POSTGRES_PORT`                   | Порт PostgreSQL                                | `45432`                        | Да           |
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
| `CLICKHOUSE_PORT`                 | Порт ClickHouse                                | `49000`                        | Нет          |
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
| `SERVICE_PORT`                    | Порт сервиса                                   | `7777`                         | Нет          |
| `SERVICE_STATIC_BASE_URL`         | Базовый URL для статики                        | `http://localhost:8080/static` | Нет          |

**Пример конфигурации для Docker:**

```bash
# License environment
API_BASE_URL=http://localhost:7777/
LOGGER_LEVEL=info
POSTGRES_HOST=postgres-license
POSTGRES_PORT=5432
POSTGRES_USERNAME=aft
POSTGRES_PASSWORD=your_secure_password
POSTGRES_DATABASE=aft
CLICKHOUSE_HOST=clickhouse-license
CLICKHOUSE_PORT=9000
SERVICE_JWT_SECRET=your_jwt_secret_key
SERVICE_PORT=7777
```

## Документация API

API-документация доступна по следующему URL после запуска приложения:

- **Swagger UI:** `http://localhost:7777/swagger/`

### Генерация документации

```bash
make swagger
```

## Миграции базы данных

```bash
cd v2/license

# PostgreSQL миграции
goose -dir migration/postgres postgres "postgres://user:password@localhost:45432/aft" up

# ClickHouse миграции
goose -dir migration/clickhouse clickhouse "clickhouse://localhost:49000/aft" up
```

## Порты

| Сервис          | Порт  | Описание         |
|-----------------|-------|------------------|
| AFT License API | 7777  | HTTP REST API    |
| PostgreSQL      | 45432 | База данных      |
| ClickHouse      | 49000 | Аналитическая БД |

## Функциональность

### Основные возможности
- Выпуск лицензий для пользователей и организаций
- Валидация лицензий по ключу
- Управление сроками действия лицензий
- Аналитика использования лицензий
- Интеграция с другими сервисами платформы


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
- Шифрование лицензионных ключей

## Контакты

- **Ответственное лицо:** Андрей Р.
- **Email:** arybalko@secureducation.ru
- **DevOps:** dshults@secureducation.ru
- **Репозиторий:** https://github.com/antiphish-team/antiphishing 
