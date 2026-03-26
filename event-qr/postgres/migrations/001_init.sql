-- ==============================================
-- Event QR Platform — начальная миграция БД
-- Запускается автоматически при первом старте
-- PostgreSQL контейнера
-- ==============================================

-- UUID генерация
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- -----------------------------------------------
-- ПОЛЬЗОВАТЕЛИ (admin / organizer / scanner)
-- -----------------------------------------------
CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name     VARCHAR(255),
    role          VARCHAR(20) NOT NULL DEFAULT 'admin',
                  -- admin | organizer | scanner
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- -----------------------------------------------
-- МЕРОПРИЯТИЯ
-- -----------------------------------------------
CREATE TABLE events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    venue       VARCHAR(255),
    starts_at   TIMESTAMPTZ NOT NULL,
    ends_at     TIMESTAMPTZ,
    capacity    INT,                          -- NULL = безлимитное
    status      VARCHAR(20) NOT NULL DEFAULT 'draft',
                -- draft | published | cancelled | finished
    created_by  UUID NOT NULL REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- -----------------------------------------------
-- БИЛЕТЫ
-- -----------------------------------------------
CREATE TABLE tickets (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id      UUID NOT NULL REFERENCES events(id) ON DELETE RESTRICT,
    holder_name   VARCHAR(255),
    holder_email  VARCHAR(255) NOT NULL,
    ticket_type   VARCHAR(50) NOT NULL DEFAULT 'general',
                  -- general | vip | staff
    status        VARCHAR(20) NOT NULL DEFAULT 'issued',
                  -- issued | scanned | cancelled
    qr_token      VARCHAR(512) NOT NULL UNIQUE,  -- подписанный HMAC токен
    pdf_path      VARCHAR(512),                  -- путь к PDF файлу
    issued_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    scanned_at    TIMESTAMPTZ,
    cancelled_at  TIMESTAMPTZ,
    CONSTRAINT tickets_scanned_at_check
        CHECK (scanned_at IS NULL OR status = 'scanned')
);

-- -----------------------------------------------
-- СЕССИИ СКАНЕРОВ
-- Сканер логинится и привязывается к мероприятию
-- -----------------------------------------------
CREATE TABLE scanner_sessions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_id   UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    token      VARCHAR(512) NOT NULL UNIQUE,  -- JWT токен сессии
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- -----------------------------------------------
-- ЛОГ СКАНИРОВАНИЙ (аудит + антифрод)
-- Пишется ВСЕГДА — даже при неудачных попытках
-- -----------------------------------------------
CREATE TABLE scan_attempts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id       UUID REFERENCES tickets(id),   -- NULL если токен невалидный
    scanner_user_id UUID REFERENCES users(id),
    event_id        UUID REFERENCES events(id),
    raw_token       VARCHAR(512),                   -- что пришло от сканера
    result          VARCHAR(30) NOT NULL,
                    -- valid | invalid_signature | already_scanned
                    -- | wrong_event | ticket_not_found | cancelled
    scanned_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    scanner_ip      INET
);

-- -----------------------------------------------
-- ОЧЕРЕДЬ EMAIL (надёжная доставка через БД)
-- Если Redis упал — письма не теряются
-- -----------------------------------------------
CREATE TABLE email_jobs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id   UUID REFERENCES tickets(id),
    recipient   VARCHAR(255) NOT NULL,
    subject     VARCHAR(255) NOT NULL,
    template    VARCHAR(50) NOT NULL,
    payload     JSONB NOT NULL DEFAULT '{}',
    status      VARCHAR(20) NOT NULL DEFAULT 'pending',
                -- pending | processing | sent | failed
    attempts    INT NOT NULL DEFAULT 0,
    last_error  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at     TIMESTAMPTZ
);

-- -----------------------------------------------
-- ИНДЕКСЫ
-- -----------------------------------------------
CREATE INDEX idx_tickets_event_id   ON tickets(event_id);
CREATE INDEX idx_tickets_status     ON tickets(status);
CREATE INDEX idx_tickets_email      ON tickets(holder_email);
CREATE INDEX idx_scan_attempts_ticket ON scan_attempts(ticket_id);
CREATE INDEX idx_scan_attempts_time   ON scan_attempts(scanned_at DESC);
CREATE INDEX idx_email_jobs_status    ON email_jobs(status) WHERE status = 'pending';
CREATE INDEX idx_scanner_sessions_token ON scanner_sessions(token);

-- -----------------------------------------------
-- ТЕСТОВЫЕ ДАННЫЕ (для разработки)
-- Пароль: admin123 (bcrypt hash)
-- -----------------------------------------------
INSERT INTO users (email, password_hash, full_name, role) VALUES
    ('admin@example.com',
     '$2b$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj/RK.s5uVeC',
     'Admin User', 'admin');
