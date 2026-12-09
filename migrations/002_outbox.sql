-- ==========================================================
-- CLEANNEST: Tabel outboxes untuk Transactional Outbox Pattern (Redis Relay)
-- Migration: 002_outbox.sql
-- ==========================================================

CREATE TABLE IF NOT EXISTS outboxes (
    id BIGSERIAL PRIMARY KEY,
    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
    retry_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_outboxes_pending ON outboxes(status, created_at);
