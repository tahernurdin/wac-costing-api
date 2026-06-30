package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"github.com/tahernurdin/wac-costing-api-go/internal/service"
)

type PurchaseHandler struct {
	svc *service.TransactionService
}

func NewPurchaseHandler(svc *service.TransactionService) *PurchaseHandler {
	return &PurchaseHandler{svc: svc}
}

func (h *PurchaseHandler) Index(c *gin.Context) {
	f := buildTransactionFilter(c)
	txns, total, err := h.svc.ListByType(c.Request.Context(), domain.TransactionTypePurchase, f)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]dto.PurchaseResponse, len(txns))
	for i := range txns {
		data[i] = toPurchaseResponse(&txns[i])
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": paginationMeta(total, f.Page, f.PerPage),
	})
}

func (h *PurchaseHandler) Store(c *gin.Context) {
	var req dto.StorePurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": err.Error()})
		return
	}
	tx, err := h.svc.Create(c.Request.Context(), domain.TransactionTypePurchase, req)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": toPurchaseResponse(tx)})
}

func (h *PurchaseHandler) Update(c *gin.Context) {
	id := paramUint(c, "id")
	var req dto.UpdatePurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": err.Error()})
		return
	}
	tx, err := h.svc.Update(c.Request.Context(), domain.TransactionTypePurchase, id, req)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toPurchaseResponse(tx)})
}

func (h *PurchaseHandler) Destroy(c *gin.Context) {
	id := paramUint(c, "id")
	if err := h.svc.Delete(c.Request.Context(), domain.TransactionTypePurchase, id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func buildTransactionFilter(c *gin.Context) dto.TransactionFilter {
	f := dto.TransactionFilter{
		DateFrom: c.Query("date_from"),
		DateTo:   c.Query("date_to"),
		PerPage:  queryInt(c, "per_page", 15),
		Page:     queryInt(c, "page", 1),
	}
	if pid := c.Query("product_id"); pid != "" {
		if v, err := strconv.ParseUint(pid, 10, 64); err == nil {
			id := uint(v)
			f.ProductID = &id
		}
	}
	return f
}
