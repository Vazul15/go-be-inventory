# Beauty inventory

Inventory tracks the number of sellable packs, not their volume or weight. Products owns pack identity, SKU, amount, unit and price. Inventory stores stock per `(pack, lot_code)` in its own `inventory` table.

Start with a new PostgreSQL database. Apply the beauty products migrations first, then start inventory against the same database. The inventory migrations do not convert clothing variants or their receipt history.

## Local development

Use the Go version from `go.mod`. Export `DB_URL` in your shell with the connection string for the database initialized by products. From the inventory repository root, run:

```sh
make build
make run
```

`make run` starts inventory on `http://localhost:8091` by default, leaving port 8090 for products. Override it with `make run PORT=8092`. Inventory applies its pending migrations on startup. Stop with Ctrl+C.

In a second terminal, set `PACK_PUBLIC_ID` to an active pack's `public_id` from products, then check availability without an admin token:

```sh
curl -i "http://localhost:8091/api/inventory/availability/packs/${PACK_PUBLIC_ID}"
```

Expect `200` and an `availability` count (zero is valid). An unknown pack returns `404`.

Run `make` for all targets. Use `make test` for Go tests and `make generate` after changing SQL. Generation requires `sqlc` and the sibling `../products` checkout. `make image` builds `go-be-inventory:dev` with Podman; it does not push the image.

To run the container, export a `DB_URL` reachable from inside the container, then run `make image` followed by `make image-run`. The API listens at `http://127.0.0.1:8091` on the host. Stop it with Ctrl+C.

## Stock receipts

`POST /api/inventory/stock-receipts` records the receipt and increases the LOT quantities in one transaction. Each line identifies an active pack under an active product. Example body:

```json
{
  "total_cost": 12000,
  "currency": "HUF",
  "items": [
    { "pack_id": "240b3b0a-a89a-48b4-9cc3-ae87f88adb7b", "lot_code": "L27A", "expires_on": "2028-06-30", "quantity": 4 }
  ]
}
```

One receipt can contain several LOTs of the same pack. Each pack and LOT pair can appear only once per receipt. Reusing an existing LOT with a different expiry returns `409` and rolls back the entire receipt.

## Reads

| GET path under `/api/inventory`              | Result                                                                                |
| -------------------------------------------- | ------------------------------------------------------------------------------------- |
| `/availability/packs/:pack_public_id`        | Sellable pack count, including zero for an active pack without receipts               |
| `/availability/products/:product_public_id`  | Sellable count across the product's active packs                                      |
| `/stock-receipts/:receipt_public_id`         | Recorded receipt with LOT codes, expiry dates and allocated costs                     |
| `/packs/:pack_public_id/procurement-summary` | Historical purchase quantities and costs grouped by currency, including expired stock |

Use the pack or product `public_id` UUID from Products in the corresponding URL. A successful response contains `packPublicID` or `productPublicID` and the `availability` count. The count is in sellable packs, not millilitres or grams. It includes the expiry day (UTC) and excludes reserved units.

An active pack under an active product returns `200` with zero availability when it has no sellable stock. Both endpoints return `400` for a malformed UUID and `404` for an unknown or unpublished resource. A product with no active packs is unpublished.

Inventory is the only source of stock quantities and LOT expiry dates. Products does not store a second stock count. Reservation and payment operations are not exposed by these GETs; reading availability does not hold or deduct stock. Restrict receipt writes to trusted callers at the gateway; this service does not authenticate these requests.

For a check without configuring a database, keep the products repository next to inventory and run `make test-postgres`. This uses Podman, OpenSSL and GNU timeout to start and remove a temporary PostgreSQL 16 container. Override `POSTGRES_IMAGE` to use a local registry. To use an existing test database instead, export `INVENTORY_TEST_DB_URL` for a database where the test user can create a schema.
