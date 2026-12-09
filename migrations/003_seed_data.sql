-- ==========================================================
-- CLEANNEST: Seed data awal katalog layanan laundry
-- Migration: 003_seed_data.sql
-- (Akun admin & kasir default di-seed otomatis via service.SeedDefaultAccounts saat startup)
-- ==========================================================

INSERT INTO services (name, category, unit, price_per_unit, min_qty, estimated_days)
SELECT * FROM (VALUES
    ('Cuci Setrika Reguler', 'kiloan', 'kg',  7000::numeric,  3::numeric, 2),
    ('Cuci Kering Lipat',    'kiloan', 'kg',  5000::numeric,  3::numeric, 2),
    ('Cuci Setrika Express', 'kiloan', 'kg',  12000::numeric, 2::numeric, 1),
    ('Bed Cover',            'satuan', 'pcs', 25000::numeric, 0::numeric, 3),
    ('Jas / Dry Clean',      'satuan', 'pcs', 35000::numeric, 0::numeric, 3),
    ('Cuci Sepatu',          'khusus', 'pcs', 30000::numeric, 0::numeric, 3),
    ('Cuci Karpet',          'khusus', 'm2',  15000::numeric, 0::numeric, 4)
) AS v(name, category, unit, price_per_unit, min_qty, estimated_days)
WHERE NOT EXISTS (SELECT 1 FROM services LIMIT 1);
