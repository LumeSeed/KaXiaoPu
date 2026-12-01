package categoryhttp

import (
	"github.com/dujiao-next/internal/logger"
	categorydomain "github.com/dujiao-next/internal/modules/catalog/category/domain"
	categorypresenter "github.com/dujiao-next/internal/modules/catalog/category/transport/presenter"
	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

type PublicQueries interface {
	ListActive() ([]categorydomain.Category, error)
}

type PublicHandler struct {
	queries       PublicQueries
	countProducts func(reseller.TenantContext) (map[uint]int64, error)
}

type categoriesWithProductCounts struct {
	Categories    []categorypresenter.Category `json:"categories"`
	ProductCounts map[uint]int64               `json:"product_counts,omitempty"`
}

func NewPublicHandler(queries PublicQueries, countProducts func(reseller.TenantContext) (map[uint]int64, error)) *PublicHandler {
	if queries == nil || countProducts == nil {
		panic("category public handler: required dependency is nil")
	}
	return &PublicHandler{queries: queries, countProducts: countProducts}
}

func (handler *PublicHandler) List(c *gin.Context) {
	categories, err := handler.queries.ListActive()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.category_fetch_failed", err)
		return
	}
	presented := categorypresenter.List(categories)
	if c.Query("include_product_counts") != "1" {
		response.Success(c, presented)
		return
	}

	result := categoriesWithProductCounts{Categories: presented}
	direct, err := handler.countProducts(reseller.TenantOrMain(c.Request.Context()))
	if err != nil {
		logger.Warnw("public_category_product_counts_failed", "error", err)
	} else {
		result.ProductCounts = aggregateProductCounts(presented, direct)
	}
	response.Success(c, result)
}

// Parent listings include direct children, while the storefront total counts each product once.
func aggregateProductCounts(categories []categorypresenter.Category, direct map[uint]int64) map[uint]int64 {
	counts := make(map[uint]int64, len(categories)+1)
	counts[0] = 0
	for _, total := range direct {
		counts[0] += total
	}
	roots := make(map[uint]bool, len(categories))
	for _, category := range categories {
		counts[category.ID] = direct[category.ID]
		if category.ParentID == 0 {
			roots[category.ID] = true
		}
	}
	for _, category := range categories {
		if roots[category.ParentID] {
			counts[category.ParentID] += direct[category.ID]
		}
	}
	return counts
}
