-- name: CreateInventory :one
INSERT INTO inventory (
    product_pack_id,
    lot_code,
    expires_on,
    on_hand
)
SELECT
    pv.id,
    sqlc.arg(lot_code),
    sqlc.arg(expires_on),
    sqlc.arg(initial_quantity)::bigint
FROM product_packs AS pv
JOIN products AS p
    ON p.id = pv.product_id
WHERE pv.public_id = sqlc.arg(product_pack_public_id)
  AND pv.is_active = TRUE
  AND p.is_active = TRUE
  AND sqlc.arg(initial_quantity)::bigint >= 0
RETURNING
    product_pack_id,
    on_hand,
    reserved,
    on_hand - reserved AS available,
    created_at,
    updated_at;


-- name: GetInventoryByPackPublicID :one
SELECT
    pv.public_id AS product_pack_public_id,
    COALESCE(SUM(i.on_hand - i.reserved), 0)::bigint AS available
FROM product_packs AS pv
LEFT JOIN inventory AS i
    ON pv.id = i.product_pack_id AND i.expires_on >= (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')::date
JOIN products AS p
    ON p.id = pv.product_id
WHERE pv.public_id = sqlc.arg(product_pack_public_id)
  AND pv.is_active = TRUE
    AND p.is_active = TRUE
GROUP BY pv.public_id;


-- name: GetInventoryByProductPublicID :one
SELECT
        p.public_id AS product_public_id,
        COALESCE(SUM(i.on_hand - i.reserved), 0)::bigint AS available
FROM products AS p
JOIN product_packs AS pv
        ON pv.product_id = p.id
LEFT JOIN inventory AS i
        ON i.product_pack_id = pv.id AND i.expires_on >= (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')::date
WHERE p.public_id = sqlc.arg(product_public_id)
    AND p.is_active = TRUE
    AND pv.is_active = TRUE
GROUP BY p.public_id;


-- name: RestockInventory :one
UPDATE inventory AS i
SET
    on_hand = i.on_hand + sqlc.arg(quantity)::bigint,
    updated_at = CURRENT_TIMESTAMP
FROM product_packs AS pv
JOIN products AS p
    ON p.id = pv.product_id
WHERE i.product_pack_id = pv.id
    AND i.lot_code = sqlc.arg(lot_code)
  AND pv.public_id = sqlc.arg(product_pack_public_id)
  AND pv.is_active = TRUE
  AND p.is_active = TRUE
  AND sqlc.arg(quantity)::bigint > 0
RETURNING
    pv.public_id AS product_pack_public_id,
    i.product_pack_id,
    i.on_hand,
    i.reserved,
    i.on_hand - i.reserved AS available,
    i.created_at,
    i.updated_at;


-- name: RemoveInventoryStock :one
UPDATE inventory AS i
SET
    on_hand = i.on_hand - sqlc.arg(quantity)::bigint,
    updated_at = CURRENT_TIMESTAMP
FROM product_packs AS pv
JOIN products AS p
    ON p.id = pv.product_id
WHERE i.product_pack_id = pv.id
    AND i.lot_code = sqlc.arg(lot_code)
  AND pv.public_id = sqlc.arg(product_pack_public_id)
  AND pv.is_active = TRUE
  AND p.is_active = TRUE
  AND sqlc.arg(quantity)::bigint > 0
  AND i.on_hand - sqlc.arg(quantity)::bigint >= i.reserved
RETURNING
    pv.public_id AS product_pack_public_id,
    i.product_pack_id,
    i.on_hand,
    i.reserved,
    i.on_hand - i.reserved AS available,
    i.created_at,
    i.updated_at;


-- name: SetInventoryStock :one
UPDATE inventory AS i
SET
    on_hand = sqlc.arg(new_on_hand)::bigint,
    updated_at = CURRENT_TIMESTAMP
FROM product_packs AS pv
JOIN products AS p
    ON p.id = pv.product_id
WHERE i.product_pack_id = pv.id
    AND i.lot_code = sqlc.arg(lot_code)
  AND pv.public_id = sqlc.arg(product_pack_public_id)
  AND pv.is_active = TRUE
  AND p.is_active = TRUE
  AND sqlc.arg(new_on_hand)::bigint >= i.reserved
RETURNING
    pv.public_id AS product_pack_public_id,
    i.product_pack_id,
    i.on_hand,
    i.reserved,
    i.on_hand - i.reserved AS available,
    i.created_at,
    i.updated_at;


-- name: ReserveInventoryStock :one
UPDATE inventory AS i
SET
    reserved = i.reserved + sqlc.arg(quantity)::bigint,
    updated_at = CURRENT_TIMESTAMP
FROM product_packs AS pv
JOIN products AS p
    ON p.id = pv.product_id
WHERE i.product_pack_id = pv.id
    AND i.lot_code = sqlc.arg(lot_code)
    AND i.expires_on >= (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')::date
  AND pv.public_id = sqlc.arg(product_pack_public_id)
  AND pv.is_active = TRUE
  AND p.is_active = TRUE
  AND sqlc.arg(quantity)::bigint > 0
  AND i.on_hand - i.reserved >= sqlc.arg(quantity)::bigint
RETURNING
    pv.public_id AS product_pack_public_id,
    i.product_pack_id,
    i.on_hand,
    i.reserved,
    i.on_hand - i.reserved AS available,
    i.created_at,
    i.updated_at;


-- name: ReleaseInventoryStock :one
UPDATE inventory AS i
SET
    reserved = i.reserved - sqlc.arg(quantity)::bigint,
    updated_at = CURRENT_TIMESTAMP
FROM product_packs AS pv
WHERE i.product_pack_id = pv.id
    AND i.lot_code = sqlc.arg(lot_code)
  AND pv.public_id = sqlc.arg(product_pack_public_id)
  AND sqlc.arg(quantity)::bigint > 0
  AND i.reserved >= sqlc.arg(quantity)::bigint
RETURNING
    pv.public_id AS product_pack_public_id,
    i.product_pack_id,
    i.on_hand,
    i.reserved,
    i.on_hand - i.reserved AS available,
    i.created_at,
    i.updated_at;


-- name: ConfirmInventorySale :one
UPDATE inventory AS i
SET
    on_hand = i.on_hand - sqlc.arg(quantity)::bigint,
    reserved = i.reserved - sqlc.arg(quantity)::bigint,
    updated_at = CURRENT_TIMESTAMP
FROM product_packs AS pv
WHERE i.product_pack_id = pv.id
    AND i.lot_code = sqlc.arg(lot_code)
    AND i.expires_on >= (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')::date
  AND pv.public_id = sqlc.arg(product_pack_public_id)
  AND sqlc.arg(quantity)::bigint > 0
  AND i.reserved >= sqlc.arg(quantity)::bigint
  AND i.on_hand >= sqlc.arg(quantity)::bigint
RETURNING
    pv.public_id AS product_pack_public_id,
    i.product_pack_id,
    i.on_hand,
    i.reserved,
    i.on_hand - i.reserved AS available,
    i.created_at,
    i.updated_at;


-- name: ListLowStockInventory :many
SELECT
    pv.public_id AS product_pack_public_id,
    pv.sku,
    pv.amount,
    pv.unit,
    p.public_id AS product_public_id,
    p.name AS product_name,
    COALESCE(SUM(i.on_hand - i.reserved), 0)::bigint AS available
FROM product_packs AS pv
LEFT JOIN inventory AS i ON pv.id = i.product_pack_id AND i.expires_on >= (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')::date
JOIN products AS p
    ON p.id = pv.product_id
WHERE pv.is_active = TRUE
  AND p.is_active = TRUE
GROUP BY pv.id, p.id
HAVING COALESCE(SUM(i.on_hand - i.reserved), 0) <= sqlc.arg(threshold)::bigint
ORDER BY
    available ASC,
    p.name ASC,
    pv.amount ASC,
    pv.unit ASC,
    pv.id ASC
LIMIT sqlc.arg(page_limit)::int
OFFSET sqlc.arg(page_offset)::int;


-- name: CountLowStockInventory :one
SELECT COUNT(*) FROM (
    SELECT pv.id FROM product_packs AS pv
    JOIN products AS p ON p.id = pv.product_id
    LEFT JOIN inventory AS i ON pv.id = i.product_pack_id AND i.expires_on >= (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')::date
    WHERE pv.is_active AND p.is_active
    GROUP BY pv.id
    HAVING COALESCE(SUM(i.on_hand - i.reserved), 0) <= sqlc.arg(threshold)::bigint
) AS low_stock;