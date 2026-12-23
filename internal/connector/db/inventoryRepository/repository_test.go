package inventoryRepository_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"

	"inventory/internal/connector/db/inventoryRepository"
	"inventory/internal/connector/db/sqlc"
	"inventory/internal/connector/restserver/endpoint/availability/get_pack_availability"
	"inventory/internal/connector/restserver/endpoint/availability/get_product_availability"
	"inventory/internal/connector/restserver/endpoint/receipt/get_pack_summary"
	"inventory/internal/connector/restserver/endpoint/receipt/get_stock_receipt"
	"inventory/internal/connector/restserver/endpoint/receipt/post_stock_receipt"
	"inventory/internal/connector/restserver/router"
	"inventory/internal/logic/availability"
	"inventory/internal/logic/stockreceipt"
	inventorymodel "inventory/internal/model/inventory"
)

func openTestCatalog(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("INVENTORY_TEST_DB_URL")
	if dsn == "" {
		t.Skip("set INVENTORY_TEST_DB_URL for PostgreSQL integration")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	schema := "inventory_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := db.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if _, err := db.Exec("SET search_path TO " + schema); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(db, "../../../../../products/internal/connector/db/migrations"); err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS("../migrations"), goose.WithTableName("inventory_goose_db_version"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestPostgresPackLots(t *testing.T) {
	db := openTestCatalog(t)
	pack, product := uuid.New(), uuid.New()
	if _, err := db.Exec(`WITH p AS (INSERT INTO products(public_id,name,slug,brand,category,currency,main_image_url) VALUES ($1,'Test','test','Brand','cream','EUR','image') RETURNING id)
        INSERT INTO product_packs(public_id,product_id,sku,amount,unit,price) SELECT $2,id,'test',50,'ml',10 FROM p`, product, pack); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	queries := sqlc.New(db)
	repo := inventoryRepository.MustNew(db, queries)
	assertAvailable := func(want int64) {
		t.Helper()
		byPack, err := repo.GetPackItemCount(ctx, pack)
		if err != nil || byPack.Availability != want {
			t.Fatalf("pack: %+v, %v; want %d", byPack, err, want)
		}
		byProduct, err := repo.GetProductAvailability(ctx, product)
		if err != nil || byProduct.Availability != want {
			t.Fatalf("product: %+v, %v; want %d", byProduct, err, want)
		}
	}
	assertAvailable(0)
	var today time.Time
	if err := db.QueryRow(`SELECT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')::date`).Scan(&today); err != nil {
		t.Fatal(err)
	}
	receipt := inventorymodel.NewStockReceipt{PublicID: uuid.New(), Currency: "EUR", TotalCost: 10, Lines: []inventorymodel.NewStockReceiptLine{
		{PackPublicID: pack, LotCode: "A", ExpiresOn: today, Quantity: 3, AllocatedCost: 6},
		{PackPublicID: pack, LotCode: "B", ExpiresOn: today.AddDate(0, 0, -1), Quantity: 2, AllocatedCost: 4},
	}}
	if _, err := repo.CreateStockReceipt(ctx, receipt); err != nil {
		t.Fatal(err)
	}
	stored, err := repo.GetStockReceipt(ctx, receipt.PublicID)
	if err != nil || len(stored.Lines) != 2 || stored.Lines[0].LotCode != "A" || stored.Lines[0].ExpiresOn != today.Format(time.DateOnly) {
		t.Fatalf("stored receipt: %+v, %v", stored, err)
	}
	assertAvailable(3)
	receipt.PublicID = uuid.New()
	receipt.Lines[1].ExpiresOn = today
	if _, err := repo.CreateStockReceipt(ctx, receipt); !errors.Is(err, inventorymodel.ErrLotExpiryConflict) {
		t.Fatalf("expected expiry conflict, got %v", err)
	}
	assertAvailable(3)
	if _, err := repo.GetStockReceipt(ctx, receipt.PublicID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected rolled back receipt, got %v", err)
	}
	summary, err := repo.GetPackProcurementSummary(ctx, pack)
	if err != nil || len(summary) != 1 || summary[0].ReceiptCount != 1 || summary[0].TotalQuantity != 5 || summary[0].TotalCost != 10 {
		t.Fatalf("summary: %+v, %v", summary, err)
	}
	reserve := sqlc.ReserveInventoryStockParams{ProductPackPublicID: pack, Quantity: 1, LotCode: "B"}
	if _, err := queries.ReserveInventoryStock(ctx, reserve); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expired reservation: %v", err)
	}
	reserve.LotCode = "A"
	if _, err := queries.ReserveInventoryStock(ctx, reserve); err != nil {
		t.Fatal(err)
	}
	assertAvailable(2)
}

func TestAvailabilityGETs(t *testing.T) {
	db := openTestCatalog(t)
	exec := func(statement string, args ...any) {
		t.Helper()
		if _, err := db.Exec(statement, args...); err != nil {
			t.Fatal(err)
		}
	}
	product, small, large := uuid.NewString(), uuid.NewString(), uuid.NewString()
	exec(`INSERT INTO products(public_id,name,slug,brand,category,currency,main_image_url) VALUES ($1,'Cream','cream','Brand','cream','EUR','image')`, product)
	exec(`INSERT INTO product_packs(public_id,product_id,sku,amount,unit,price) SELECT $1,id,'small',30,'ml',10 FROM products UNION ALL SELECT $2::uuid,id,'large',50,'ml',15 FROM products`, small, large)
	repo := inventoryRepository.MustNew(db, sqlc.New(db))
	reads := availability.MustNew(repo)
	receipts := stockreceipt.MustNew(repo)
	engine := gin.New()
	router.MustNew(get_pack_availability.MustNew(reads), get_product_availability.MustNew(reads), post_stock_receipt.MustNew(receipts), get_stock_receipt.MustNew(receipts), get_pack_summary.MustNew(receipts)).Register(engine)
	check := func(resource, id string, status int, count int64) {
		t.Helper()
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/inventory/availability/"+resource+"/"+id, nil))
		if response.Code != status {
			t.Fatalf("GET %s/%s: %d %s; want %d", resource, id, response.Code, response.Body, status)
		}
		if status != http.StatusOK {
			return
		}
		var body struct {
			PackID    string `json:"packPublicID"`
			ProductID string `json:"productPublicID"`
			Available *int64 `json:"availability"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		gotID := body.PackID
		if resource == "products" {
			gotID = body.ProductID
		}
		if gotID != id || body.Available == nil || *body.Available != count {
			t.Fatalf("GET %s/%s: %s; want %d", resource, id, response.Body, count)
		}
	}
	check("packs", small, 200, 0)
	check("products", product, 200, 0)
	exec(`INSERT INTO inventory(product_pack_id,lot_code,expires_on,on_hand,reserved)
		SELECT id,'A',(now() at time zone 'UTC')::date,3000000000,2 FROM product_packs WHERE public_id=$1
		UNION ALL SELECT id,'B',DATE '2000-01-01',50,0 FROM product_packs WHERE public_id=$1
		UNION ALL SELECT id,'C',DATE '9999-12-31',7,1 FROM product_packs WHERE public_id=$2`, small, large)
	check("packs", small, 200, 2999999998)
	check("packs", large, 200, 6)
	check("products", product, 200, 3000000004)
	exec(`UPDATE product_packs SET is_active=false WHERE public_id=$1`, large)
	check("packs", large, 404, 0)
	check("products", product, 200, 2999999998)
	exec(`UPDATE products SET is_active=false`)
	check("packs", small, 404, 0)
	check("products", product, 404, 0)
	exec(`UPDATE product_packs SET is_active=false`)
	exec(`UPDATE products SET is_active=true`)
	check("products", product, 404, 0)
	for _, resource := range []string{"packs", "products"} {
		check(resource, uuid.NewString(), 404, 0)
		check(resource, "not-a-uuid", 400, 0)
	}
}
