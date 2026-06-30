CREATE TABLE IF NOT EXISTS products (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name       VARCHAR(255)    NOT NULL,
    sku        VARCHAR(255)    NOT NULL,
    deleted_at DATETIME(3)     NULL,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Virtual column: 1 when the row is live, NULL when soft-deleted.
-- This lets the composite unique index on (sku, active_flag) allow multiple
-- deleted rows with the same SKU while still enforcing one live row per SKU.
ALTER TABLE products
    ADD COLUMN active_flag TINYINT UNSIGNED GENERATED ALWAYS AS (
        CASE WHEN deleted_at IS NULL THEN 1 END
    ) VIRTUAL,
    ADD UNIQUE KEY uq_products_sku_active (sku, active_flag),
    ADD INDEX idx_products_name (name);
