# Caching Web Service

REST-сервис для хранения и раздачи электронных документов.

Проект строится как модульный монолит на Go:

- PostgreSQL — источник истины для пользователей, документов и прав доступа;
- Redis — распределённый кеш и хранилище отозванных JWT;
- локальное файловое хранилище — содержимое файлов документов;
- `net/http` — HTTP-транспорт без фреймворка;
- JWT access tokens — аутентификация API.

## Требования

- Go 1.24 или новее;
- Docker Desktop с Docker Compose;
- Git.

## Быстрый старт

1. Создать локальную конфигурацию:

   ```powershell
   Copy-Item .env.example .env
   ```

2. Заменить `ADMIN_TOKEN` и `JWT_SECRET` в `.env` на случайные строки длиной не менее 32 символов.

3. Запустить PostgreSQL и Redis:

   ```powershell
   docker compose -f deploy/docker-compose.yml --env-file .env up -d
   ```

4. Загрузить переменные окружения в текущую сессию PowerShell и запустить сервер:

   ```powershell
   Get-Content .env | ForEach-Object {
       if ($_ -and -not $_.StartsWith('#')) {
           $name, $value = $_ -split '=', 2
           [Environment]::SetEnvironmentVariable($name, $value, 'Process')
       }
   }
   go run ./cmd/server
   ```

5. Проверить health endpoint:

   ```powershell
   Invoke-WebRequest http://localhost:8080/health
   ```

Ожидаемый ответ:

```json
{"status":"ok"}
```

Остановить зависимости:

```powershell
docker compose -f deploy/docker-compose.yml --env-file .env down
```

Чтобы удалить также локальные данные PostgreSQL и Redis:

```powershell
docker compose -f deploy/docker-compose.yml --env-file .env down -v
```

## Конфигурация

Полный шаблон находится в [.env.example](.env.example). Файл `.env` не добавляется в Git.

Обязательные секреты:

- `ADMIN_TOKEN` — фиксированный токен администратора для регистрации;
- `JWT_SECRET` — секрет подписи JWT.

Секреты не должны попадать в логи, исходный код или Git-репозиторий.


## Проверки

```powershell
gofmt -w cmd internal
go test ./...
go vet ./...
```