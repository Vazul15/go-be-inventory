-- +goose Up
CREATE TABLE inventory (
    product_pack_id BIGINT NOT NULL,
    lot_code VARCHAR(100) NOT NULL CHECK (btrim(lot_code) <> ''),
    expires_on DATE NOT NULL,
    PRIMARY KEY (product_pack_id, lot_code),

    on_hand BIGINT NOT NULL DEFAULT 0,
    reserved BIGINT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT inventory_product_pack_fk
        FOREIGN KEY (product_pack_id)
        REFERENCES product_packs(id)
        ON DELETE RESTRICT,

    CONSTRAINT inventory_on_hand_check CHECK (on_hand >= 0),
    CONSTRAINT inventory_reserved_check CHECK (reserved >= 0 AND reserved <= on_hand)
);

CREATE TABLE stock_receipts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE,
    total_cost BIGINT NOT NULL,
    currency CHAR(3) NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT stock_receipts_total_cost_check CHECK (total_cost > 0),
    CONSTRAINT stock_receipts_currency_format_check CHECK (currency ~ '^[A-Z]{3}$')
);

CREATE TABLE stock_receipt_lines (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    stock_receipt_id BIGINT NOT NULL,
    product_pack_id BIGINT NOT NULL,
    lot_code VARCHAR(100) NOT NULL,
    expires_on DATE NOT NULL,
    quantity BIGINT NOT NULL,
    allocated_cost BIGINT NOT NULL,

    CONSTRAINT stock_receipt_lines_receipt_fk
        FOREIGN KEY (stock_receipt_id) REFERENCES stock_receipts(id) ON DELETE RESTRICT,
    CONSTRAINT stock_receipt_lines_pack_fk
        FOREIGN KEY (product_pack_id) REFERENCES product_packs(id) ON DELETE RESTRICT,
    CONSTRAINT stock_receipt_lines_quantity_check CHECK (quantity > 0),
    CONSTRAINT stock_receipt_lines_allocated_cost_check CHECK (allocated_cost >= 0),
    CONSTRAINT stock_receipt_lines_pack_unique UNIQUE (stock_receipt_id, product_pack_id, lot_code)
);

CREATE INDEX stock_receipt_lines_pack_id_idx ON stock_receipt_lines(product_pack_id);