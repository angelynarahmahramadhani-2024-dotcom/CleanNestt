-- ==========================================================
-- CLEANNEST: SISTEM MANAJEMEN LAUNDRY (KILOAN & SATUAN)
-- Migration: 000001_init_schema.down.sql
-- ==========================================================

DROP TABLE IF EXISTS order_status_logs CASCADE;
DROP TABLE IF EXISTS payments CASCADE;
DROP TABLE IF EXISTS order_items CASCADE;
DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS services CASCADE;
DROP TABLE IF EXISTS customers CASCADE;
DROP TABLE IF EXISTS users CASCADE;
