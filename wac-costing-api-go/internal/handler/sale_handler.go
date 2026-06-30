package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"github.com/tahernurdin/wac-costing-api-go/internal/service"
)

type SaleHandler struct {
	svc *service.TransactionService
}

func NewSaleHandler(svc *service.TransactionService) *SaleHandler {
	return &SaleHandler{svc: svc}
}

func (h *SaleHandler) Index(c *gin.Context) {
	f := buildTransactionFilter(c)
	txns, total, err := h.svc.ListByType(c.Request.Context(), domain.TransactionTypeSale, f)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]dto.SaleResponse, len(txns))
	for i := range txns {
		data[i] = toSaleResponse(&txns[i])
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": paginationMeta(total, f.Page, f.PerPage),
	})
}

func (h *SaleHandler) Store(c *gin.Context) {
	var req dto.StoreSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": err.Error()})
		return
	}
	tx, err := h.svc.Create(c.Request.Context(), domain.TransactionTypeSale, req)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": toSaleResponse(tx)})
}

func (h *SaleHandler) Update(c *gin.Context) {
	id := paramUint(c, "id")
	var req dto.UpdateSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": err.Error()})
		return
	}
	tx, err := h.svc.Update(c.Request.Context(), domain.TransactionTypeSale, id, req)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toSaleResponse(tx)})
}

func (h *SaleHandler) Destroy(c *gin.Context) {
	id := paramUint(c, "id")
	if err := h.svc.Delete(c.Request.Context(), domain.TransactionTypeSale, id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
