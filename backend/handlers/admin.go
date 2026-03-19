package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"totp-server/middleware"
	"totp-server/models"
	"totp-server/services"
	"totp-server/utils"
)

// AdminHandler 管理后台处理器
type AdminHandler struct {
	authService *services.AuthService
	db          *sqlx.DB
}

// NewAdminHandler 创建管理员处理器
func NewAdminHandler(authService *services.AuthService, db *sqlx.DB) *AdminHandler {
	return &AdminHandler{
		authService: authService,
		db:          db,
	}
}

// ListUsersRequest 用户列表查询参数
type ListUsersRequest struct {
	Page         int    `query:"page" validate:"omitempty,min=1"`
	PageSize     int    `query:"page_size" validate:"omitempty,min=1,max=100"`
	Search       string `query:"search" validate:"omitempty,max=50"`
	SSOProvider  string `query:"sso_provider" validate:"omitempty,oneof=local oauth2 ldap oidc"`
	IsActive     *bool  `query:"is_active"`
}

// ListUsers 获取用户列表
func (h *AdminHandler) ListUsers(c echo.Context) error {
	// 获取当前用户（已验证为管理员）
	adminID := middleware.GetUserID(c)
	
	var req ListUsersRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid request parameters")
	}
	
	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	
	// 构建查询
	query := `SELECT id, employee_id, sso_provider, role, is_active, 
	          last_login_at, created_at, updated_at 
	          FROM users WHERE 1=1`
	countQuery := `SELECT COUNT(*) FROM users WHERE 1=1`
	var args []interface{}
	argCount := 1
	
	// 搜索条件
	if req.Search != "" {
		query += ` AND (employee_id ILIKE $` + strconv.Itoa(argCount) + `)`
		countQuery += ` AND (employee_id ILIKE $` + strconv.Itoa(argCount) + `)`
		args = append(args, "%"+req.Search+"%")
		argCount++
	}
	
	// SSO Provider 筛选
	if req.SSOProvider != "" {
		query += ` AND sso_provider = $` + strconv.Itoa(argCount)
		countQuery += ` AND sso_provider = $` + strconv.Itoa(argCount)
		args = append(args, req.SSOProvider)
		argCount++
	}
	
	// 状态筛选
	if req.IsActive != nil {
		query += ` AND is_active = $` + strconv.Itoa(argCount)
		countQuery += ` AND is_active = $` + strconv.Itoa(argCount)
		args = append(args, *req.IsActive)
		argCount++
	}
	
	// 排除当前管理员自己
	query += ` AND id != $` + strconv.Itoa(argCount)
	countQuery += ` AND id != $` + strconv.Itoa(argCount)
	args = append(args, adminID)
	argCount++
	
	// 获取总数
	var total int
	if err := h.db.Get(&total, countQuery, args[:len(args)-1]...); err != nil {
		total = 0
	}
	
	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	query += ` ORDER BY created_at DESC LIMIT $` + strconv.Itoa(argCount) + ` OFFSET $` + strconv.Itoa(argCount+1)
	args = append(args, req.PageSize, offset)
	
	var users []models.User
	if err := h.db.Select(&users, query, args...); err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to fetch users")
	}
	
	// 转换为用户信息列表
	userInfos := make([]*models.UserInfo, len(users))
	for i, u := range users {
		userInfos[i] = u.ToUserInfo()
	}
	
	return utils.Success(c, map[string]interface{}{
		"total":      total,
		"page":       req.Page,
		"page_size":  req.PageSize,
		"items":      userInfos,
	})
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	IsActive *bool   `json:"is_active,omitempty"`
	Role     *string `json:"role,omitempty" validate:"omitempty,oneof=user admin"`
}

// UpdateUser 更新用户状态
func (h *AdminHandler) UpdateUser(c echo.Context) error {
	adminID := middleware.GetUserID(c)
	
	// 解析目标用户 ID
	targetID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid user id")
	}
	
	// 不能操作自己
	if targetID == adminID {
		return utils.Error(c, http.StatusBadRequest, 3002, "cannot modify your own account")
	}
	
	var req UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid request body")
	}
	
	if err := utils.Validate.Struct(&req); err != nil {
		return utils.ValidationError(c, utils.FormatValidationErrors(err))
	}
	
	// 检查至少有一个字段
	if req.IsActive == nil && req.Role == nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "no fields to update")
	}
	
	// 查询目标用户是否存在
	var existing models.User
	if err := h.db.Get(&existing, `SELECT id, employee_id, is_active, role FROM users WHERE id = $1`, targetID); err != nil {
		return utils.Error(c, http.StatusNotFound, utils.ErrNotFound, "user not found")
	}
	
	// 构建更新语句
	updateQuery := "UPDATE users SET "
	var updateArgs []interface{}
	updateCount := 1
	
	if req.IsActive != nil {
		updateQuery += `is_active = $` + strconv.Itoa(updateCount) + `, `
		updateArgs = append(updateArgs, *req.IsActive)
		updateCount++
		
		// 如果禁用用户，撤销其所有 Token
		if !*req.IsActive && existing.IsActive {
			h.db.Exec("DELETE FROM refresh_tokens WHERE user_id = $1", targetID)
		}
	}
	
	if req.Role != nil {
		updateQuery += `role = $` + strconv.Itoa(updateCount) + `, `
		updateArgs = append(updateArgs, *req.Role)
		updateCount++
	}
	
	updateQuery += `updated_at = NOW() WHERE id = $` + strconv.Itoa(updateCount)
	updateArgs = append(updateArgs, targetID)
	
	// 执行更新
	if _, err := h.db.Exec(updateQuery, updateArgs...); err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to update user")
	}
	
	// 记录管理日志
	_, _ = h.db.Exec(
		`INSERT INTO admin_logs (admin_id, action, target_type, target_id, old_value, new_value, ip_address) 
		 VALUES ($1, 'update_user', 'user', $2, $3, $4, $5)`,
		adminID, targetID, 
		map[string]interface{}{"is_active": existing.IsActive, "role": existing.Role},
		map[string]interface{}{"is_active": req.IsActive, "role": req.Role},
		c.RealIP(),
	)
	
	// 返回更新后的用户
	var updated models.User
	if err := h.db.Get(&updated, 
		`SELECT id, employee_id, sso_provider, role, is_active, 
		        last_login_at, created_at, updated_at 
		 FROM users WHERE id = $1`, targetID); err != nil {
		return utils.Success(c, map[string]interface{}{"id": targetID, "message": "updated"})
	}
	
	return utils.Success(c, updated.ToUserInfo())
}

// ResetPassword 重置用户密码
func (h *AdminHandler) ResetPassword(c echo.Context) error {
	adminID := middleware.GetUserID(c)
	
	// 解析目标用户 ID
	targetID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid user id")
	}
	
	// 重置密码
	if err := h.authService.ResetPassword(adminID, targetID); err != nil {
		switch err.Error() {
		case "cannot reset your own password":
			return utils.Error(c, http.StatusBadRequest, 3002, "cannot reset your own password")
		case "user not found":
			return utils.Error(c, http.StatusNotFound, utils.ErrNotFound, "user not found")
		case "cannot reset password for SSO user":
			return utils.Error(c, http.StatusBadRequest, 3004, "cannot reset password for SSO user")
		default:
			return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to reset password")
		}
	}
	
	// 查询用户信息用于响应
	var user models.User
	if err := h.db.Get(&user, `SELECT id, employee_id FROM users WHERE id = $1`, targetID); err != nil {
		return utils.Success(c, map[string]interface{}{
			"user_id":   targetID,
			"reset_at":  time.Now(),
			"note":      "password has been reset to employee_id",
		})
	}
	
	return utils.Success(c, map[string]interface{}{
		"user_id":      user.ID,
		"employee_id":  user.EmployeeID,
		"reset_at":     time.Now(),
		"note":         "password has been reset to employee_id",
	})
}
