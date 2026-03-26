# Event QR Platform

Платформа для управления мероприятиями с антифрод QR-билетами и веб-сканером.

## Стек

- **Go** — api-gateway, ticket-svc (QR генерация и валидация)
- **Python/Django** — admin панель
- **PostgreSQL** — основная БД
- **Redis** — очереди
- **Scanner PWA** — веб-сканер с доступом к камере, без установки приложения

## Как запустить

```bash
git clone https://github.com/sigmaverstalshik/Event-QR-Platform
cd event-qr
cp .env.example .env
docker compose up --build
```

Admin: http://localhost/admin
Scanner: http://localhost/scanner

## Архитектура

```
Browser (Admin)       Browser (Scanner)
       │                     │
       └──────────┬──────────┘
                  ▼
            api-gateway (Go)
            JWT · routing · CORS
                  │
       ┌──────────┴──────────┐
       ▼                     ▼
  ticket-svc            event-admin
  QR gen/validate       Django UI
  (Go)                  (Python)
       │                     │
       └──────────┬──────────┘
                  ▼
            PostgreSQL + Redis
```

## Безопасность QR

QR-код — подписанный HMAC-SHA256 токен:
```
{ticketId}.{eventId}.{issuedAt}.{HMAC(payload, SECRET)}
```

При сканировании сервис проверяет подпись, мероприятие и статус билета. Повторное сканирование возвращает `already_scanned`. Атомарный UPDATE защищает от двойного прохода при одновременных запросах.

## Структура проекта

```
event-qr/
├── api-gateway/      # Go, JWT авторизация и роутинг
├── ticket-svc/       # Go, билеты и QR
├── event-admin/      # Python/Django, admin UI
├── scanner-pwa/      # HTML/JS, веб-сканер
├── postgres/         # SQL миграции
└── docker-compose.yml
```

## Переменные окружения

| Переменная | Описание |
|---|---|
| `POSTGRES_PASSWORD` | Пароль БД |
| `JWT_SECRET` | Ключ JWT |
| `QR_SECRET` | Ключ HMAC подписи QR |
| `DJANGO_SECRET_KEY` | Django secret |
| `SMTP_*` | Настройки email |