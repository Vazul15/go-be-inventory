-- name: CreateStockReceipt :one
INSERT INTO stock_receipts (
    public_id,
    total_cost,
    currency,
    received_at
)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(total_cost),
    sqlc.arg(currency),
    COALESCE(sqlc.narg(received_at)::timestamptz, CURRENT_TIMESTAMP)
)
RETURNING
    id,
    public_id,
    total_cost,
    currency,
    received_at,
    created_at;

-- name: GetActiveReceiptPack :one
SELECT pv.id FROM product_packs AS pv
JOIN products AS p ON p.id = pv.product_id
WHERE pv.public_id = sqlc.arg(product_pack_public_id) AND pv.is_active AND p.is_active
FOR SHARE OF pv, p;

-- name: RestockInventoryForReceipt :execrows
INSERT INTO inventory AS current_inventory (
    product_pack_id,
    lot_code,
    expires_on,
    on_hand
)
VALUES (
    sqlc.arg(product_pack_id),
    sqlc.arg(lot_code),
    sqlc.arg(expires_on),
    sqlc.arg(quantity)::bigint
)
ON CONFLICT (product_pack_id, lot_code) DO UPDATE
SET
    on_hand = current_inventory.on_hand + EXCLUDED.on_hand,
    updated_at = CURRENT_TIMESTAMP
WHERE current_inventory.expires_on = EXCLUDED.expires_on;

-- name: CreateStockReceiptLine :exec
INSERT INTO stock_receipt_lines (
    stock_receipt_id,
    product_pack_id,
    lot_code,
    expires_on,
    quantity,
    allocated_cost
)
VALUES (
    sqlc.arg(stock_receipt_id),
    sqlc.arg(product_pack_id),
    sqlc.arg(lot_code),
    sqlc.arg(expires_on),
    sqlc.arg(quantity),
    sqlc.arg(allocated_cost)
);

-- name: GetStockReceiptByPublicID :one
SELECT
    id,
    public_id,
    total_cost,
    currency,
    received_at,
    created_at
FROM stock_receipts
WHERE public_id = sqlc.arg(public_id);

-- name: ListStockReceiptLines :many
SELECT
    pv.public_id AS product_pack_public_id,
    line.lot_code,
    line.expires_on,
    line.quantity,
    line.allocated_cost
FROM stock_receipt_lines AS line
JOIN product_packs AS pv
    ON pv.id = line.product_pack_id
WHERE line.stock_receipt_id = sqlc.arg(stock_receipt_id)
ORDER BY line.id;

-- name: GetPackProcurementSummary :many
SELECT
    pv.public_id AS product_pack_public_id,
    receipt.currency,
    COUNT(DISTINCT receipt.id) AS receipt_count,
    SUM(line.quantity)::bigint AS total_quantity,
    SUM(line.allocated_cost)::bigint AS total_cost
FROM stock_receipt_lines AS line
JOIN stock_receipts AS receipt
    ON receipt.id = line.stock_receipt_id
JOIN product_packs AS pv
    ON pv.id = line.product_pack_id
WHERE pv.public_id = sqlc.arg(product_pack_public_id)
GROUP BY pv.public_id, receipt.currency
ORDER BY receipt.currency;
