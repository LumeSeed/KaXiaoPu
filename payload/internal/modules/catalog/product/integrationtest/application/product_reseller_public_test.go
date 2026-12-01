package integrationtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	paymentgormstore "github.com/dujiao-next/internal/modules/payment/infrastructure/gormstore"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	ordergormstore "github.com/dujiao-next/internal/modules/order/infrastructure/gormstore"

	resellergormstore "github.com/dujiao-next/internal/modules/reseller/infrastructure/gormstore"

	resellerdomain "github.com/dujiao-next/internal/modules/reseller/domain"

	cardsecretdomain "github.com/dujiao-next/internal/modules/cardsecret/domain"
	cardsecretgormstore "github.com/dujiao-next/internal/modules/cardsecret/infrastructure/gormstore"
	memberleveldomain "github.com/dujiao-next/internal/modules/memberlevel/domain"

	mappingdomain "github.com/dujiao-next/internal/modules/catalog/mapping/domain"

	catalogproductbootstrap "github.com/dujiao-next/internal/bootstrap/catalogproduct"
	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"

	categorydomain "github.com/dujiao-next/internal/modules/catalog/category/domain"

	productgormstore "github.com/dujiao-next/internal/modules/catalog/product/store/gormstore"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"

	"github.com/dujiao-next/internal/constants"
	cartdomain "github.com/dujiao-next/internal/modules/cart/domain"
	cartgormstore "github.com/dujiao-next/internal/modules/cart/infrastructure/gormstore"
	categorygormstore "github.com/dujiao-next/internal/modules/catalog/category/infrastructure/gormstore"
	categoryhttp "github.com/dujiao-next/internal/modules/catalog/category/transport/http"
	mappinggormstore "github.com/dujiao-next/internal/modules/catalog/mapping/infrastructure/gormstore"
	memberlevelgormstore "github.com/dujiao-next/internal/modules/memberlevel/infrastructure/gormstore"
	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newProductServiceForResellerPublicTest(t *testing.T) (catalogproductbootstrap.Services, *resellergormstore.Store, *gorm.DB) {
	t.Helper()

	dsn := fmt.Sprintf("file:product_reseller_public_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(
		&userdomain.User{},
		&categorydomain.Category{},
		&productdomain.Product{},
		&productdomain.ProductSKU{},
		&cardsecretdomain.Secret{},
		&cardsecretdomain.Batch{},
		&memberleveldomain.MemberLevelPrice{},
		&memberleveldomain.UserProductPrice{},
		&cartdomain.Item{},
		&mappingdomain.Mapping{},
		&mappingdomain.SKUMapping{},
		&orderdomain.Order{},
		&orderdomain.OrderItem{},
		&paymentdomain.PaymentChannel{},
		&resellerdomain.Profile{},
		&resellerdomain.ProductSetting{},
	); err != nil {
		t.Fatalf("auto migrate product reseller public tables failed: %v", err)
	}

	productRepo := productgormstore.NewProductStore(db)
	svc := catalogproductbootstrap.New(catalogproductbootstrap.Dependencies{
		Products:          productRepo,
		CategoryCounts:    productRepo,
		SKUs:              productgormstore.NewSKUStore(db),
		CardSecrets:       cardsecretgormstore.New(db),
		CardSecretBatches: cardsecretgormstore.NewBatch(db),
		Categories:        categorygormstore.NewCategoryStore(db),
		MemberLevelPrices: memberlevelgormstore.NewPriceStore(db),
		UserPrices:        memberlevelgormstore.NewUserPriceStore(db),
		Carts:             cartgormstore.New(db),
		ProductMappings:   mappinggormstore.NewMappingStore(db),
		Orders:            ordergormstore.New(db, "test-guest-credential-secret-with-32-bytes"),
		PaymentChannels:   paymentgormstore.NewChannelStore(db),
	})
	return svc, resellergormstore.New(db), db
}

func seedResellerPublicProduct(t *testing.T, db *gorm.DB, categoryID uint, slug string, skuCount int) (productdomain.Product, []productdomain.ProductSKU) {
	t.Helper()
	product := productdomain.Product{
		CategoryID:      categoryID,
		Slug:            slug,
		TitleJSON:       jsonmap.JSON{"zh-CN": slug},
		PriceAmount:     money.FromDecimal(decimal.NewFromInt(100)),
		PurchaseType:    constants.ProductPurchaseMember,
		FulfillmentType: constants.FulfillmentTypeManual,
		IsActive:        true,
		SortOrder:       10,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatalf("create product %s failed: %v", slug, err)
	}
	skus := make([]productdomain.ProductSKU, 0, skuCount)
	for i := 0; i < skuCount; i++ {
		sku := productdomain.ProductSKU{
			ProductID:        product.ID,
			SKUCode:          fmt.Sprintf("%s-sku-%d", slug, i+1),
			PriceAmount:      money.FromDecimal(decimal.NewFromInt(int64(100 + i))),
			CostPriceAmount:  money.FromDecimal(decimal.NewFromInt(50)),
			ManualStockTotal: constants.ManualStockUnlimited,
			IsActive:         true,
			SortOrder:        skuCount - i,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}
		if err := db.Create(&sku).Error; err != nil {
			t.Fatalf("create sku %s failed: %v", sku.SKUCode, err)
		}
		skus = append(skus, sku)
	}
	return product, skus
}

func createResellerPublicSetting(t *testing.T, db *gorm.DB, setting resellerdomain.ProductSetting) resellerdomain.ProductSetting {
	t.Helper()
	wantListed := setting.IsListed
	if err := db.Create(&setting).Error; err != nil {
		t.Fatalf("create reseller product setting failed: %v", err)
	}
	if !wantListed {
		if err := db.Model(&resellerdomain.ProductSetting{}).
			Where("id = ?", setting.ID).
			Update("is_listed", false).Error; err != nil {
			t.Fatalf("force reseller product setting hidden failed: %v", err)
		}
		setting.IsListed = false
	}
	return setting
}

func TestProductServiceListPublicForTenantExcludesResellerHiddenProductsBeforePagination(t *testing.T) {
	svc, resellerRepo, db := newProductServiceForResellerPublicTest(t)
	category := categorydomain.Category{Slug: "reseller-public", NameJSON: jsonmap.JSON{"zh-CN": "reseller-public"}, IsActive: true}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category failed: %v", err)
	}
	owner := userdomain.User{Email: "reseller-public-owner@example.com", PasswordHash: "hash"}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatalf("create owner failed: %v", err)
	}
	profile := resellerdomain.Profile{UserID: owner.ID, Status: resellerdomain.ProfileStatusActive}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatalf("create profile failed: %v", err)
	}

	visible, _ := seedResellerPublicProduct(t, db, category.ID, "visible", 1)
	productHidden, _ := seedResellerPublicProduct(t, db, category.ID, "product-hidden", 1)
	allSKUHidden, allHiddenSKUs := seedResellerPublicProduct(t, db, category.ID, "all-sku-hidden", 2)
	partialSKUHidden, partialHiddenSKUs := seedResellerPublicProduct(t, db, category.ID, "partial-sku-hidden", 2)

	createResellerPublicSetting(t, db, resellerdomain.ProductSetting{ResellerID: profile.ID, ProductID: productHidden.ID, SKUID: 0, IsListed: false, PricingMode: resellerdomain.PricingModeInherit})
	for _, sku := range allHiddenSKUs {
		createResellerPublicSetting(t, db, resellerdomain.ProductSetting{ResellerID: profile.ID, ProductID: allSKUHidden.ID, SKUID: sku.ID, IsListed: false, PricingMode: resellerdomain.PricingModeInherit})
	}
	createResellerPublicSetting(t, db, resellerdomain.ProductSetting{ResellerID: profile.ID, ProductID: partialSKUHidden.ID, SKUID: partialHiddenSKUs[0].ID, IsListed: false, PricingMode: resellerdomain.PricingModeInherit})

	tenant := reseller.ResellerTenantContext("shop.example.test", profile.ID, owner.ID, "shop.example.test")
	rows, total, err := svc.Read.ListPublicForTenant(tenant, resellerRepo, "", "", 1, 20)
	if err != nil {
		t.Fatalf("ListPublicForTenant failed: %v", err)
	}
	if total != 2 {
		t.Fatalf("expected total=2 after excluding hidden products before pagination, got %d", total)
	}
	got := map[uint]bool{}
	for _, product := range rows {
		got[product.ID] = true
	}
	if !got[visible.ID] || !got[partialSKUHidden.ID] || got[productHidden.ID] || got[allSKUHidden.ID] {
		t.Fatalf("unexpected products after reseller filtering: %+v", got)
	}
}

func TestProductServiceGetPublicBySlugForTenantRejectsHiddenProduct(t *testing.T) {
	svc, resellerRepo, db := newProductServiceForResellerPublicTest(t)
	category := categorydomain.Category{Slug: "reseller-detail", NameJSON: jsonmap.JSON{"zh-CN": "reseller-detail"}, IsActive: true}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category failed: %v", err)
	}
	owner := userdomain.User{Email: "reseller-detail-owner@example.com", PasswordHash: "hash"}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatalf("create owner failed: %v", err)
	}
	profile := resellerdomain.Profile{UserID: owner.ID, Status: resellerdomain.ProfileStatusActive}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatalf("create profile failed: %v", err)
	}
	hidden, _ := seedResellerPublicProduct(t, db, category.ID, "hidden-detail", 1)
	createResellerPublicSetting(t, db, resellerdomain.ProductSetting{ResellerID: profile.ID, ProductID: hidden.ID, SKUID: 0, IsListed: false, PricingMode: resellerdomain.PricingModeInherit})

	tenant := reseller.ResellerTenantContext("shop.example.test", profile.ID, owner.ID, "shop.example.test")
	_, err := svc.Read.GetPublicBySlugForTenant(tenant, resellerRepo, hidden.Slug)
	if err != productcontract.ErrNotFound {
		t.Fatalf("expected productcontract.ErrNotFound for hidden detail, got %v", err)
	}
}

func TestPublicCategoryProductCounts(t *testing.T) {
	services, resellerRepo, db := newProductServiceForResellerPublicTest(t)
	createCategory := func(slug string, parentID uint, active bool) uint {
		category := categorydomain.Category{
			Slug: slug, ParentID: parentID, IsActive: active, NameJSON: jsonmap.JSON{"en-US": slug},
		}
		require.NoError(t, db.Create(&category).Error)
		if !active {
			require.NoError(t, db.Model(&category).Update("is_active", false).Error)
		}
		return category.ID
	}
	root := createCategory("root", 0, true)
	child := createCategory("child", root, true)
	empty := createCategory("empty", root, true)
	inactive := createCategory("inactive", 0, false)
	seedResellerPublicProduct(t, db, root, "direct", 1)
	hidden, _ := seedResellerPublicProduct(t, db, child, "child-product", 1)
	draft, _ := seedResellerPublicProduct(t, db, root, "draft", 1)
	require.NoError(t, db.Model(&draft).Update("is_active", false).Error)
	deleted, _ := seedResellerPublicProduct(t, db, root, "deleted", 1)
	require.NoError(t, productgormstore.NewProductStore(db).Delete(fmt.Sprint(deleted.ID)))
	seedResellerPublicProduct(t, db, inactive, "inactive-category-product", 1)

	owner := userdomain.User{Email: "category-counts-owner@example.test", PasswordHash: "hash"}
	require.NoError(t, db.Create(&owner).Error)
	profile := resellerdomain.Profile{UserID: owner.ID, Status: resellerdomain.ProfileStatusActive}
	require.NoError(t, db.Create(&profile).Error)
	createResellerPublicSetting(t, db, resellerdomain.ProductSetting{
		ResellerID: profile.ID, ProductID: hidden.ID, IsListed: false, PricingMode: resellerdomain.PricingModeInherit,
	})

	counterCalls := 0
	handler := categoryhttp.NewPublicHandler(categorygormstore.NewCategoryStore(db), func(tenant reseller.TenantContext) (map[uint]int64, error) {
		counterCalls++
		return services.Read.CountPublicByCategory(tenant, resellerRepo)
	})
	engine := gin.New()
	categoryhttp.RegisterPublicRoutes(engine.Group("/public"), handler)
	request := func(path string, tenant reseller.TenantContext) json.RawMessage {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req = req.WithContext(reseller.WithTenantContext(req.Context(), tenant))
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		var envelope struct{ Data json.RawMessage }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
		return envelope.Data
	}

	main := reseller.MainTenantContext("main.example.test")
	var legacy []json.RawMessage
	require.NoError(t, json.Unmarshal(request("/public/categories", main), &legacy))
	require.Len(t, legacy, 3)
	require.Zero(t, counterCalls)

	for _, test := range []struct {
		name   string
		tenant reseller.TenantContext
		counts map[uint]int64
	}{
		{"main", main, map[uint]int64{0: 2, root: 2, child: 1, empty: 0}},
		{"reseller", reseller.ResellerTenantContext("shop.example.test", profile.ID, owner.ID, "shop.example.test"),
			map[uint]int64{0: 1, root: 1, child: 0, empty: 0}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var result struct {
				Categories []json.RawMessage
				Counts     map[uint]int64 `json:"product_counts"`
			}
			require.NoError(t, json.Unmarshal(request("/public/categories?include_product_counts=1", test.tenant), &result))
			require.Equal(t, legacy, result.Categories)
			require.Equal(t, test.counts, result.Counts)
		})
	}
	require.Equal(t, 2, counterCalls)
}
