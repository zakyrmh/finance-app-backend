-- Seed kategori default untuk setiap user yang sudah ada.
-- Idempotent: hanya insert kategori yang belum ada untuk user tsb.
-- Kategori kini wajib per item transaksi, termasuk transaksi bertipe transfer.

WITH defaults(name, type) AS (
    VALUES
        ('Makanan', 'expense'),
        ('Minuman', 'expense'),
        ('Transportasi', 'expense'),
        ('Belanja', 'expense'),
        ('Tagihan', 'expense'),
        ('Kesehatan', 'expense'),
        ('Gaji', 'income'),
        ('Bonus', 'income'),
        ('Investasi', 'income'),
        ('Lainnya', 'income'),
        ('Transfer Internal', 'transfer')
)
INSERT INTO finance_app.categories (user_id, name, type)
SELECT u.id, d.name, d.type::finance_app.transaction_type
FROM finance_app.users u
CROSS JOIN defaults d
WHERE NOT EXISTS (
    SELECT 1 FROM finance_app.categories c
    WHERE c.user_id = u.id AND c.name = d.name AND c.type = d.type::finance_app.transaction_type
);
