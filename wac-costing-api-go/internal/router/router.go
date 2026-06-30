package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tahernurdin/wac-costing-api-go/internal/handler"
	"github.com/tahernurdin/wac-costing-api-go/internal/middleware"
	"github.com/tahernurdin/wac-costing-api-go/internal/service"
)

type Handlers struct {
	Auth     *handler.AuthHandler
	Product  *handler.ProductHandler
	Purchase *handler.PurchaseHandler
	Sale     *handler.SaleHandler
}

func Setup(r *gin.Engine, h *Handlers, authSvc *service.AuthService) {
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")

	// Public
	api.POST("/register", h.Auth.Register)
	api.POST("/login", h.Auth.Login)

	// Protected — requires valid JWT
	auth := api.Group("/", middleware.Auth(authSvc))

	auth.POST("/logout", h.Auth.Logout)
	auth.POST("/refresh", h.Auth.Refresh)
	auth.GET("/me", h.Auth.Me)

	// Products
	auth.GET("/products", h.Product.Index)
	auth.POST("/products", h.Product.Store)
	auth.GET("/products/:id", h.Product.Show)
	auth.PATCH("/products/:id", h.Product.Update)
	auth.DELETE("/products/:id", h.Product.Destroy)

	// Purchases
	auth.GET("/purchases", h.Purchase.Index)
	auth.POST("/purchases", h.Purchase.Store)
	auth.PATCH("/purchases/:id", h.Purchase.Update)
	auth.DELETE("/purchases/:id", h.Purchase.Destroy)

	// Sales
	auth.GET("/sales", h.Sale.Index)
	auth.POST("/sales", h.Sale.Store)
	auth.PATCH("/sales/:id", h.Sale.Update)
	auth.DELETE("/sales/:id", h.Sale.Destroy)

	// Demo role-based routes
	auth.GET("/admin-dashboard", middleware.Role("admin"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Welcome to the Admin Dashboard!"})
	})
	auth.GET("/user-dashboard", middleware.Role("user"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Welcome to the User Dashboard!"})
	})
}
