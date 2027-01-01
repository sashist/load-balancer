# go-load-balancer

HTTP reverse proxy и балансировщик нагрузки на Go.

## Возможности

- Балансировка Round-Robin между пулом бэкендов.
- Активные TCP health checks.
- Пропуск упавших бэкендов; если живых нет — `503 Service Unavailable`.
- Rate limiting по IP (Token Bucket, `429 Too Many Requests`).
- Graceful shutdown.

## Структура

```text
cmd/
  proxy/       # прокси
  backend/     # тестовый бэкенд
internal/
  balancer/    # пул серверов и round-robin
  health/      # периодические TCP-проверки
  limiter/     # token bucket и HTTP middleware
```

## Запуск

Поднять 3 тестовых бэкенда в отдельных терминалах:

```bash
go run ./cmd/backend -port 8081
go run ./cmd/backend -port 8082
go run ./cmd/backend -port 8083
```

Запустить прокси:

```bash
go run ./cmd/proxy
```


## Флаги

`cmd/proxy`:

| Флаг | По умолчанию | Описание |
| --- | --- | --- |
| `-port` | `9000` | Порт прокси |
| `-backends` | `http://localhost:8081,http://localhost:8082,http://localhost:8083` | Список бэкендов через запятую |
| `-capacity` | `5` | Размер бакета (burst) на IP |
| `-refill-rate` | `5` | Пополнение токенов в секунду на IP |

`cmd/backend`:

| Флаг | По умолчанию | Описание |
| --- | --- | --- |
| `-port` | `8081` | Порт бэкенда |

## Команды

```bash
make build   # сборка бинарников в ./bin
make test    # тесты с -race
make lint    # golangci-lint
make audit   # тесты, vet, gofmt, staticcheck, govulncheck
make clean   # удалить ./bin
```
