package handlers

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"bookkeeping-api/config"
	"bookkeeping-api/middleware"
	"bookkeeping-api/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// --- Auth ---

// Register godoc
// @Summary 注册
// @Tags 认证
// @Accept json
// @Produce json
// @Param body body registerInput true "注册信息"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /auth/register [post]
func Register(c *gin.Context) {
	var input registerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if input.Username == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "用户名和密码不能为空"})
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	user := models.User{Username: input.Username, Password: string(hash), Nickname: input.Nickname}
	if result := config.DB.Create(&user); result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "用户名已存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "注册成功", "data": user})
}

// Login godoc
// @Summary 登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param body body loginInput true "登录信息"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	var user models.User
	if result := config.DB.Where("username = ?", input.Username).First(&user); result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "用户名或密码错误"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "用户名或密码错误"})
		return
	}
	claims := &middleware.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, _ := token.SignedString(middleware.JWTSecret)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "登录成功", "data": gin.H{"token": tokenStr, "user": user}})
}

// GetProfile godoc
// @Summary 获取当前用户
// @Tags 认证
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/profile [get]
func GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var user models.User
	config.DB.First(&user, userID)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": user})
}

// --- Accounts ---

// ListAccounts godoc
// @Summary 获取账本列表
// @Tags 账本
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /accounts [get]
func ListAccounts(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var accounts []models.Account
	config.DB.Where("user_id = ?", userID).Find(&accounts)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": accounts})
}

// CreateAccount godoc
// @Summary 创建账本
// @Tags 账本
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body accountInput true "账本信息"
// @Success 200 {object} map[string]interface{}
// @Router /accounts [post]
func CreateAccount(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var input accountInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	account := models.Account{UserID: userID, Name: input.Name, Icon: input.Icon, Color: input.Color}
	config.DB.Create(&account)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": account})
}

// UpdateAccount godoc
// @Summary 更新账本
// @Tags 账本
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "账本ID"
// @Param body body accountInput true "账本信息"
// @Success 200 {object} map[string]interface{}
// @Router /accounts/{id} [put]
func UpdateAccount(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id := c.Param("id")
	var input accountInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	var account models.Account
	if config.DB.Where("id = ? AND user_id = ?", id, userID).First(&account).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "账本不存在"})
		return
	}
	config.DB.Model(&account).Updates(map[string]interface{}{"name": input.Name, "icon": input.Icon, "color": input.Color})
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": account})
}

// DeleteAccount godoc
// @Summary 删除账本
// @Tags 账本
// @Produce json
// @Security BearerAuth
// @Param id path int true "账本ID"
// @Success 200 {object} map[string]interface{}
// @Router /accounts/{id} [delete]
func DeleteAccount(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id := c.Param("id")
	config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Account{})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// --- Categories ---

// ListCategories godoc
// @Summary 获取分类列表
// @Tags 分类
// @Produce json
// @Security BearerAuth
// @Param type query string false "类型: expense/income"
// @Success 200 {object} map[string]interface{}
// @Router /categories [get]
func ListCategories(c *gin.Context) {
	userID := middleware.GetUserID(c)
	query := config.DB.Where("user_id = ? OR is_default = ?", userID, true)
	if t := c.Query("type"); t != "" {
		query = query.Where("type = ?", t)
	}
	var categories []models.Category
	query.Order("sort_order ASC").Find(&categories)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": categories})
}

// CreateCategory godoc
// @Summary 创建分类
// @Tags 分类
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body categoryInput true "分类信息"
// @Success 200 {object} map[string]interface{}
// @Router /categories [post]
func CreateCategory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var input categoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	cat := models.Category{UserID: userID, Name: input.Name, Icon: input.Icon, Color: input.Color, Type: input.Type, IsDefault: false}
	config.DB.Create(&cat)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": cat})
}

// UpdateCategory godoc
// @Summary 更新分类
// @Tags 分类
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "分类ID"
// @Param body body categoryInput true "分类信息"
// @Success 200 {object} map[string]interface{}
// @Router /categories/{id} [put]
func UpdateCategory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id := c.Param("id")
	var input categoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	var cat models.Category
	if config.DB.Where("id = ? AND user_id = ?", id, userID).First(&cat).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "分类不存在"})
		return
	}
	config.DB.Model(&cat).Updates(map[string]interface{}{"name": input.Name, "icon": input.Icon, "color": input.Color, "type": input.Type})
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": cat})
}

// DeleteCategory godoc
// @Summary 删除分类
// @Tags 分类
// @Produce json
// @Security BearerAuth
// @Param id path int true "分类ID"
// @Success 200 {object} map[string]interface{}
// @Router /categories/{id} [delete]
func DeleteCategory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id := c.Param("id")
	config.DB.Where("id = ? AND user_id = ? AND is_default = ?", id, userID, false).Delete(&models.Category{})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// --- Transactions ---

// ListTransactions godoc
// @Summary 获取交易列表
// @Tags 交易
// @Produce json
// @Security BearerAuth
// @Param account_id query int false "账本ID"
// @Param start_date query string false "开始日期 YYYY-MM-DD"
// @Param end_date query string false "结束日期 YYYY-MM-DD"
// @Param category_id query int false "分类ID"
// @Param type query string false "类型: expense/income"
// @Param page query int false "页码"
// @Param limit query int false "每页数量"
// @Success 200 {object} map[string]interface{}
// @Router /transactions [get]
func ListTransactions(c *gin.Context) {
	userID := middleware.GetUserID(c)
	query := config.DB.Where("user_id = ?", userID)
	if v := c.Query("account_id"); v != "" { query = query.Where("account_id = ?", v) }
	if v := c.Query("start_date"); v != "" { query = query.Where("date >= ?", v) }
	if v := c.Query("end_date"); v != "" { query = query.Where("date <= ?", v) }
	if v := c.Query("category_id"); v != "" { query = query.Where("category_id = ?", v) }
	if v := c.Query("type"); v != "" { query = query.Where("type = ?", v) }

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 { page = 1 }
	if limit < 1 || limit > 100 { limit = 20 }

	var total int64
	query.Model(&models.Transaction{}).Count(&total)

	var transactions []models.Transaction
	query.Order("date DESC, created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&transactions)

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"items": transactions, "total": total, "page": page, "limit": limit}})
}

// GetTransaction godoc
// @Summary 获取交易详情
// @Tags 交易
// @Produce json
// @Security BearerAuth
// @Param id path int true "交易ID"
// @Success 200 {object} map[string]interface{}
// @Router /transactions/{id} [get]
func GetTransaction(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var tx models.Transaction
	if config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&tx).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "交易不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tx})
}

// CreateTransaction godoc
// @Summary 创建交易
// @Tags 交易
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body transactionInput true "交易信息"
// @Success 200 {object} map[string]interface{}
// @Router /transactions [post]
func CreateTransaction(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var input transactionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	tx := models.Transaction{
		UserID: userID, AccountID: input.AccountID, CategoryID: input.CategoryID,
		Amount: input.Amount, Type: input.Type, Note: input.Note, Date: input.Date, TagIDs: input.TagIDs,
	}
	config.DB.Create(&tx)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tx})
}

// UpdateTransaction godoc
// @Summary 更新交易
// @Tags 交易
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "交易ID"
// @Param body body transactionInput true "交易信息"
// @Success 200 {object} map[string]interface{}
// @Router /transactions/{id} [put]
func UpdateTransaction(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id := c.Param("id")
	var input transactionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	var tx models.Transaction
	if config.DB.Where("id = ? AND user_id = ?", id, userID).First(&tx).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "交易不存在"})
		return
	}
	config.DB.Model(&tx).Updates(map[string]interface{}{
		"account_id": input.AccountID, "category_id": input.CategoryID,
		"amount": input.Amount, "type": input.Type, "note": input.Note,
		"date": input.Date, "tag_ids": input.TagIDs,
	})
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tx})
}

// DeleteTransaction godoc
// @Summary 删除交易
// @Tags 交易
// @Produce json
// @Security BearerAuth
// @Param id path int true "交易ID"
// @Success 200 {object} map[string]interface{}
// @Router /transactions/{id} [delete]
func DeleteTransaction(c *gin.Context) {
	userID := middleware.GetUserID(c)
	config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).Delete(&models.Transaction{})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// TransactionSummary godoc
// @Summary 收支汇总
// @Tags 交易
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
// @Param account_id query int false "账本ID"
// @Success 200 {object} map[string]interface{}
// @Router /transactions/summary [get]
func TransactionSummary(c *gin.Context) {
	userID := middleware.GetUserID(c)
	query := config.DB.Model(&models.Transaction{}).Where("user_id = ?", userID)
	if v := c.Query("start_date"); v != "" { query = query.Where("date >= ?", v) }
	if v := c.Query("end_date"); v != "" { query = query.Where("date <= ?", v) }
	if v := c.Query("account_id"); v != "" { query = query.Where("account_id = ?", v) }

	summaryScope := func(db *gorm.DB) *gorm.DB {
		db = db.Where("user_id = ?", userID)
		if v := c.Query("start_date"); v != "" { db = db.Where("date >= ?", v) }
		if v := c.Query("end_date"); v != "" { db = db.Where("date <= ?", v) }
		if v := c.Query("account_id"); v != "" { db = db.Where("account_id = ?", v) }
		return db
	}

	var income, expense int64
	config.DB.Model(&models.Transaction{}).Where("type = ?", "income").Scopes(summaryScope).Select("COALESCE(SUM(amount),0)").Scan(&income)
	config.DB.Model(&models.Transaction{}).Where("type = ?", "expense").Scopes(summaryScope).Select("COALESCE(SUM(amount),0)").Scan(&expense)

	_ = query
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"income": income, "expense": expense, "balance": income - expense}})
}

// --- Budgets ---

// ListBudgets godoc
// @Summary 获取预算列表
// @Tags 预算
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /budgets [get]
func ListBudgets(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var budgets []models.Budget
	config.DB.Where("user_id = ?", userID).Order("month DESC").Find(&budgets)
	for i := range budgets {
		var bcs []models.BudgetCategory
		config.DB.Where("budget_id = ?", budgets[i].ID).Find(&bcs)
		budgets[i].Amount = budgets[i].Amount // keep
		_ = bcs
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": budgets})
}

// CreateBudget godoc
// @Summary 创建/更新预算
// @Tags 预算
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body budgetInput true "预算信息"
// @Success 200 {object} map[string]interface{}
// @Router /budgets [post]
func CreateBudget(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var input budgetInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	// Upsert
	var existing models.Budget
	result := config.DB.Where("user_id = ? AND account_id = ? AND month = ?", userID, input.AccountID, input.Month).First(&existing)
	budget := existing
	if result.Error != nil {
		budget = models.Budget{UserID: userID, AccountID: input.AccountID, Month: input.Month, Amount: input.Amount}
		config.DB.Create(&budget)
	} else {
		config.DB.Model(&budget).Update("amount", input.Amount)
	}

	// Update budget categories
	if len(input.Categories) > 0 {
		config.DB.Where("budget_id = ?", budget.ID).Delete(&models.BudgetCategory{})
		for _, bc := range input.Categories {
			config.DB.Create(&models.BudgetCategory{BudgetID: budget.ID, CategoryID: bc.CategoryID, Amount: bc.Amount})
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": budget})
}

// DeleteBudget godoc
// @Summary 删除预算
// @Tags 预算
// @Produce json
// @Security BearerAuth
// @Param id path int true "预算ID"
// @Success 200 {object} map[string]interface{}
// @Router /budgets/{id} [delete]
func DeleteBudget(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id := c.Param("id")
	config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Budget{})
	config.DB.Where("budget_id = ?", id).Delete(&models.BudgetCategory{})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// --- Tags ---

// ListTags godoc
// @Summary 获取标签列表
// @Tags 标签
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /tags [get]
func ListTags(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var tags []models.Tag
	config.DB.Where("user_id = ?", userID).Find(&tags)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tags})
}

// CreateTag godoc
// @Summary 创建标签
// @Tags 标签
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body tagInput true "标签信息"
// @Success 200 {object} map[string]interface{}
// @Router /tags [post]
func CreateTag(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var input tagInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	tag := models.Tag{UserID: userID, Name: input.Name, Color: input.Color}
	config.DB.Create(&tag)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tag})
}

// UpdateTag godoc
// @Summary 更新标签
// @Tags 标签
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "标签ID"
// @Param body body tagInput true "标签信息"
// @Success 200 {object} map[string]interface{}
// @Router /tags/{id} [put]
func UpdateTag(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id := c.Param("id")
	var input tagInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	var tag models.Tag
	if config.DB.Where("id = ? AND user_id = ?", id, userID).First(&tag).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "标签不存在"})
		return
	}
	config.DB.Model(&tag).Updates(map[string]interface{}{"name": input.Name, "color": input.Color})
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tag})
}

// DeleteTag godoc
// @Summary 删除标签
// @Tags 标签
// @Produce json
// @Security BearerAuth
// @Param id path int true "标签ID"
// @Success 200 {object} map[string]interface{}
// @Router /tags/{id} [delete]
func DeleteTag(c *gin.Context) {
	userID := middleware.GetUserID(c)
	config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).Delete(&models.Tag{})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// --- Reimbursements ---

// ListReimbursements godoc
// @Summary 获取报销列表
// @Tags 报销
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /reimbursements [get]
func ListReimbursements(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var items []models.Reimbursement
	config.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&items)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": items})
}

// CreateReimbursement godoc
// @Summary 创建报销
// @Tags 报销
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body reimbursementInput true "报销信息"
// @Success 200 {object} map[string]interface{}
// @Router /reimbursements [post]
func CreateReimbursement(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var input reimbursementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	item := models.Reimbursement{UserID: userID, Amount: input.Amount, CategoryID: input.CategoryID, Note: input.Note, Status: input.Status}
	config.DB.Create(&item)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": item})
}

// UpdateReimbursement godoc
// @Summary 更新报销
// @Tags 报销
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "报销ID"
// @Param body body reimbursementInput true "报销信息"
// @Success 200 {object} map[string]interface{}
// @Router /reimbursements/{id} [put]
func UpdateReimbursement(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id := c.Param("id")
	var input reimbursementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	var item models.Reimbursement
	if config.DB.Where("id = ? AND user_id = ?", id, userID).First(&item).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "报销记录不存在"})
		return
	}
	config.DB.Model(&item).Updates(map[string]interface{}{"amount": input.Amount, "category_id": input.CategoryID, "note": input.Note, "status": input.Status})
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": item})
}

// DeleteReimbursement godoc
// @Summary 删除报销
// @Tags 报销
// @Produce json
// @Security BearerAuth
// @Param id path int true "报销ID"
// @Success 200 {object} map[string]interface{}
// @Router /reimbursements/{id} [delete]
func DeleteReimbursement(c *gin.Context) {
	userID := middleware.GetUserID(c)
	config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).Delete(&models.Reimbursement{})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// --- Export ---

// ExportCSV godoc
// @Summary 导出CSV
// @Tags 导出
// @Produce text/csv
// @Security BearerAuth
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
// @Param account_id query int false "账本ID"
// @Success 200 {string} string
// @Router /export/csv [get]
func ExportCSV(c *gin.Context) {
	userID := middleware.GetUserID(c)
	query := config.DB.Where("user_id = ?", userID)
	if v := c.Query("start_date"); v != "" { query = query.Where("date >= ?", v) }
	if v := c.Query("end_date"); v != "" { query = query.Where("date <= ?", v) }
	if v := c.Query("account_id"); v != "" { query = query.Where("account_id = ?", v) }

	var transactions []models.Transaction
	query.Order("date DESC").Find(&transactions)

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=transactions_%s.csv", time.Now().Format("20060102")))
	writer := csv.NewWriter(c.Writer)
	writer.Write([]string{"日期", "类型", "分类ID", "金额(分)", "备注"})
	for _, tx := range transactions {
		writer.Write([]string{tx.Date, tx.Type, strconv.Itoa(int(tx.CategoryID)), strconv.FormatInt(tx.Amount, 10), tx.Note})
	}
	writer.Flush()
}

// --- Input types ---

type registerInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname"`
}

type loginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type accountInput struct {
	Name  string `json:"name" binding:"required"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

type categoryInput struct {
	Name  string `json:"name" binding:"required"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
	Type  string `json:"type" binding:"required"`
}

type transactionInput struct {
	AccountID  uint   `json:"account_id" binding:"required"`
	CategoryID uint   `json:"category_id" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
	Type       string `json:"type" binding:"required"`
	Note       string `json:"note"`
	Date       string `json:"date" binding:"required"`
	TagIDs     string `json:"tag_ids"`
}

type budgetInput struct {
	AccountID  uint                `json:"account_id" binding:"required"`
	Month      string              `json:"month" binding:"required"`
	Amount     int64               `json:"amount"`
	Categories []budgetCategoryInp `json:"categories"`
}

type budgetCategoryInp struct {
	CategoryID uint  `json:"category_id"`
	Amount     int64 `json:"amount"`
}

type tagInput struct {
	Name  string `json:"name" binding:"required"`
	Color string `json:"color"`
}

type reimbursementInput struct {
	Amount     int64  `json:"amount" binding:"required"`
	CategoryID uint   `json:"category_id"`
	Note       string `json:"note"`
	Status     string `json:"status"`
}
