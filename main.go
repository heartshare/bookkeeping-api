package main

import (
	"log"

	"bookkeeping-api/config"
	"bookkeeping-api/docs"
	"bookkeeping-api/handlers"
	"bookkeeping-api/middleware"
	"bookkeeping-api/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title 记账 App API
// @version 1.0
// @description 记账应用后端 API
// @host localhost:3000
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	_ = docs.SwaggerInfo
	config.InitDB()

	// Auto migrate
	config.DB.AutoMigrate(
		&models.User{},
		&models.Account{},
		&models.Category{},
		&models.Transaction{},
		&models.Budget{},
		&models.BudgetCategory{},
		&models.Tag{},
		&models.Reimbursement{},
	)

	// Seed default categories
	models.SeedCategories()

	r := gin.Default()

	// CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")

	// Auth
	auth := api.Group("/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
		auth.GET("/profile", middleware.JWTAuth(), handlers.GetProfile)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.JWTAuth())
	{
		// Accounts
		protected.GET("/accounts", handlers.ListAccounts)
		protected.POST("/accounts", handlers.CreateAccount)
		protected.PUT("/accounts/:id", handlers.UpdateAccount)
		protected.DELETE("/accounts/:id", handlers.DeleteAccount)

		// Categories
		protected.GET("/categories", handlers.ListCategories)
		protected.POST("/categories", handlers.CreateCategory)
		protected.PUT("/categories/:id", handlers.UpdateCategory)
		protected.DELETE("/categories/:id", handlers.DeleteCategory)

		// Transactions
		protected.GET("/transactions", handlers.ListTransactions)
		protected.GET("/transactions/summary", handlers.TransactionSummary)
		protected.GET("/transactions/:id", handlers.GetTransaction)
		protected.POST("/transactions", handlers.CreateTransaction)
		protected.PUT("/transactions/:id", handlers.UpdateTransaction)
		protected.DELETE("/transactions/:id", handlers.DeleteTransaction)

		// Budgets
		protected.GET("/budgets", handlers.ListBudgets)
		protected.POST("/budgets", handlers.CreateBudget)
		protected.DELETE("/budgets/:id", handlers.DeleteBudget)

		// Tags
		protected.GET("/tags", handlers.ListTags)
		protected.POST("/tags", handlers.CreateTag)
		protected.PUT("/tags/:id", handlers.UpdateTag)
		protected.DELETE("/tags/:id", handlers.DeleteTag)

		// Reimbursements
		protected.GET("/reimbursements", handlers.ListReimbursements)
		protected.POST("/reimbursements", handlers.CreateReimbursement)
		protected.PUT("/reimbursements/:id", handlers.UpdateReimbursement)
		protected.DELETE("/reimbursements/:id", handlers.DeleteReimbursement)

		// Export
		protected.GET("/export/csv", handlers.ExportCSV)
	}

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Token 调试工具（开发环境：用用户名密码获取 token）
	r.GET("/api/debug/token", func(c *gin.Context) {
		username := c.Query("username")
		password := c.Query("password")
		if username == "" || password == "" {
			c.JSON(400, gin.H{"error": "需要参数: ?username=xxx&password=xxx"})
			return
		}
		var user models.User
		if err := config.DB.Where("username = ?", username).First(&user).Error; err != nil {
			c.JSON(404, gin.H{"error": "用户不存在"})
			return
		}
		// 验证密码
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			c.JSON(401, gin.H{"error": "密码错误"})
			return
		}
		token, _ := middleware.GenerateToken(user.ID, user.Username)
		c.JSON(200, gin.H{
			"token":  token,
			"user_id": user.ID,
			"message": "复制 token 到 Swagger UI 顶部 Authorize 按钮中（格式: Bearer <token>）",
		})
	})

	log.Println("Server running on :3000")
	r.Run(":3000")
}
