package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"totp-server/middleware"
	"totp-server/models"
	"totp-server/services"
	"totp-server/utils"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *services.AuthService
	db          interface{ QueryRow(query string, args ...interface{}) interface{ Scan(dest ...interface{}) error } }
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// SetDB 设置数据库连接（用于查询 TOTP 数量等）
func (h *AuthHandler) SetDB(db interface{ QueryRow(query string, args ...interface{}) interface{ Scan(dest ...interface{}) error } }) {
	h.db = db
}

// Register 用户注册
func (h *AuthHandler) Register(c echo.Context) error {
	var req models.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid request body")
	}

	if err := utils.Validate.Struct(&req); err != nil {
		return utils.ValidationError(c, utils.FormatValidationErrors(err))
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		if err.Error() == "employee_id already exists" {
			return utils.Error(c, http.StatusConflict, utils.ErrEmployeeIDExists, "employee_id already exists")
		}
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "registration failed")
	}

	return utils.SuccessWithStatus(c, http.StatusCreated, user.ToUserInfo())
}

// Login 用户登录
func (h *AuthHandler) Login(c echo.Context) error {
	var req models.LoginRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid request body")
	}

	if err := utils.Validate.Struct(&req); err != nil {
		return utils.ValidationError(c, utils.FormatValidationErrors(err))
	}

	ip := c.RealIP()
	userAgent := c.Request().UserAgent()

	tokens, err := h.authService.Login(&req, ip, userAgent)
	if err != nil {
		switch err.Error() {
		case "invalid employee_id or password":
			return utils.Error(c, http.StatusUnauthorized, utils.ErrInvalidCredentials, "invalid employee_id or password")
		case "account is disabled":
			return utils.Error(c, http.StatusForbidden, utils.ErrAccountDisabled, "account is disabled")
		default:
			return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "login failed")
		}
	}

	return utils.Success(c, tokens)
}

// Refresh 刷新 Token
func (h *AuthHandler) Refresh(c echo.Context) error {
	var req models.RefreshRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid request body")
	}

	if req.RefreshToken == "" {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "refresh_token is required")
	}

	tokens, err := h.authService.Refresh(req.RefreshToken)
	if err != nil {
		switch err.Error() {
		case "refresh token has expired":
			return utils.Error(c, http.StatusUnauthorized, utils.ErrRefreshTokenExpired, "refresh token has expired")
		case "invalid token type":
			return utils.Error(c, http.StatusUnauthorized, utils.ErrInvalidRefreshToken, "invalid refresh token")
		case "user not found":
			return utils.Error(c, http.StatusUnauthorized, utils.ErrInvalidToken, "user not found")
		case "account is disabled":
			return utils.Error(c, http.StatusForbidden, utils.ErrAccountDisabled, "account is disabled")
		default:
			return utils.Error(c, http.StatusUnauthorized, utils.ErrInvalidRefreshToken, "invalid refresh token")
		}
	}

	return utils.Success(c, tokens)
}

// Logout 用户登出
func (h *AuthHandler) Logout(c echo.Context) error {
	// TODO: 实现 Token 撤销逻辑（如需要）
	// 当前 JWT 无状态实现，客户端删除 Token 即可
	return utils.Success(c, nil)
}

// Me 获取当前用户信息
func (h *AuthHandler) Me(c echo.Context) error {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		return utils.Error(c, http.StatusUnauthorized, utils.ErrUnauthorized, "unauthorized")
	}

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		if err.Error() == "user not found" {
			return utils.Error(c, http.StatusNotFound, utils.ErrNotFound, "user not found")
		}
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to get user info")
	}

	// 获取 TOTP 数量
	var totpCount int
	// TODO: 通过数据库查询 TOTP 数量
	totpCount = 0

	response := struct {
		*models.UserInfo
		TOTPCount int `json:"totp_count"`
	}{
		UserInfo:  user.ToUserInfo(),
		TOTPCount: totpCount,
	}

	return utils.Success(c, response)
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c echo.Context) error {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		return utils.Error(c, http.StatusUnauthorized, utils.ErrUnauthorized, "unauthorized")
	}

	var req models.ChangePasswordRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid request body")
	}

	if err := utils.Validate.Struct(&req); err != nil {
		return utils.ValidationError(c, utils.FormatValidationErrors(err))
	}

	if err := h.authService.ChangePassword(userID, req.OldPassword, req.NewPassword); err != nil {
		switch err.Error() {
		case "old password is incorrect":
			return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidCredentials, "old password is incorrect")
		case "user not found":
			return utils.Error(c, http.StatusNotFound, utils.ErrNotFound, "user not found")
		default:
			return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to change password")
		}
	}

	return utils.Success(c, nil)
}
