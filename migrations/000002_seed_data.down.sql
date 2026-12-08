DELETE FROM services WHERE name IN (
    'Cuci Setrika Reguler', 'Cuci Kering Lipat', 'Cuci Setrika Express',
    'Bed Cover', 'Jas / Dry Clean', 'Cuci Sepatu', 'Cuci Karpet'
);
DELETE FROM users WHERE email IN ('admin@cleannest.com', 'kasir@cleannest.com');
