-- ==========================================================
-- CLEANNEST: Seed data awal (akun default & katalog layanan)
-- Password akun default: password123 (hash PBKDF2-SHA256)
-- ==========================================================

INSERT INTO users (name, email, password_hash, role) VALUES
    ('Admin CleanNest', 'admin@cleannest.com', 'pbkdf2_sha256$100000$oy2bko7QWwvvQxBmNNRl4Q$KSNgvcgB7dnWiOxeBUxYrSGOIFCb7qvcoExyd1B+5xA', 'admin'),
    ('Budi Kasir',    'kasir@cleannest.com', 'pbkdf2_sha256$100000$oy2bko7QWwvvQxBmNNRl4Q$KSNgvcgB7dnWiOxeBUxYrSGOIFCb7qvcoExyd1B+5xA', 'kasir')
ON CONFLICT (email) DO NOTHING;

INSERT INTO services (name, category, unit, price_per_unit, min_qty, estimated_days) VALUES
    ('Cuci Setrika Reguler', 'kiloan', 'kg',  7000,  3, 2),
    ('Cuci Kering Lipat',    'kiloan', 'kg',  5000,  3, 2),
    ('Cuci Setrika Express', 'kiloan', 'kg',  12000, 2, 1),
    ('Bed Cover',            'satuan', 'pcs', 25000, 0, 3),
    ('Jas / Dry Clean',      'satuan', 'pcs', 35000, 0, 3),
    ('Cuci Sepatu',          'khusus', 'pcs', 30000, 0, 3),
    ('Cuci Karpet',          'khusus', 'm2',  15000, 0, 4);
