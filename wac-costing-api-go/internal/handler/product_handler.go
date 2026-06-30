package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"github.com/tahernurdin/wac-costing-api-go/internal/service"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) Index(c *gin.Context) {
	f := dto.ProductFilter{
		Search:      c.Query("search"),
		CreatedFrom: c.Query("created_from"),
		CreatedTo:   c.Query("created_to"),
		PerPage:     queryInt(c, "per_page", 15),
		Page:        queryInt(c, "page", 1),
	}
	products, total, err := h.svc.Paginate(c.Request.Context(), f)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]dto.ProductResponse, len(products))
	for i := range products {
		data[i] = toProductResponse(&products[i])
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": paginationMeta(total, f.Page, f.PerPage),
	})
}

func (h *ProductHandler) Store(c *gin.Context) {
	var req dto.StoreProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": err.Error()})
		return
	}
	product, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": toProductResponse(product)})
}

func (h *ProductHandler) Show(c *gin.Context) {
	id := paramUint(c, "id")
	product, err := h.svc.FindByID(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toProductResponse(product)})
}

func (h *ProductHandler) Update(c *gin.Context) {
	id := paramUint(c, "id")
	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": err.Error()})
		return
	}
	product, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toProductResponse(product)})
}

func (h *ProductHandler) Destroy(c *gin.Context) {
	id := paramUint(c, "id")
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// --- helpers ---

func paramUint(c *gin.Context, name string) uint {
	v, _ := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(v)
}

func queryInt(c *gin.Context, name string, fallback int) int {
	if s := c.Query(name); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			return v
		}
	}
	return fallback
}
