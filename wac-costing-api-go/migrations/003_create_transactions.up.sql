CREATE TABLE IF NOT EXISTS transactions (
    id               BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT PRIMARY KEY,
    product_id       BIGINT UNSIGNED  NOT NULL,
    type             VARCHAR(20)      NOT NULL,
    date             DATE             NOT NULL,
    quantity         DECIMAL(15, 2)   NOT NULL,
    buying_price     DECIMAL(15, 2)   NULL,
    calculated_cost  DECIMAL(20, 6)   NULL,
    wac_at_time      DECIMAL(20, 6)   NULL,
    quantity_on_hand DECIMAL(15, 2)   NULL,
    value_on_hand    DECIMAL(20, 6)   NULL,
    deleted_at       DATETIME(3)      NULL,
    created_at       DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at       DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),

    CONSTRAINT fk_transactions_product FOREIGN KEY (product_id) REFERENCES products (id),
    INDEX idx_transactions_product_id (product_id),
    INDEX idx_transactions_date (date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Virtual column for unique constraint with soft-delete support.
-- active_flag is 1 for live rows and NULL for soft-deleted rows.
-- UNIQUE(product_id, date, active_flag) allows many deleted rows per
-- (product, date) pair while enforcing exactly one live row per pair.
ALTER TABLE transactions
    ADD COLUMN active_flag TINYINT UNSIGNED GENERATED ALWAYS AS (
        CASE WHEN deleted_at IS NULL THEN 1 END
    ) VIRTUAL,
    ADD UNIQUE KEY uq_transactions_product_date_active (product_id, date, active_flag);
