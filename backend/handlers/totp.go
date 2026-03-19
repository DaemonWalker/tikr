package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"totp-server/db"
	"totp-server/middleware"
	"totp-server/models"
	"totp-server/services"
	"totp-server/utils"
)

// TOTPHandler TOTP 处理器
type TOTPHandler struct {
	totpService     *services.TOTPService
	exportLogService *services.ExportLogService
	db              *db.DB
}

// NewTOTPHandler 创建 TOTP 处理器
func NewTOTPHandler(totpService *services.TOTPService, exportLogService *services.ExportLogService, database *db.DB) *TOTPHandler {
	return &TOTPHandler{
		totpService:      totpService,
		exportLogService: exportLogService,
		db:               database,
	}
}

// List 获取 TOTP 列表
func (h *TOTPHandler) List(c echo.Context) error {
	userID := middleware.GetUserID(c)

	favoriteOnly := c.QueryParam("favorite_only") == "true"

	query := `SELECT id, name, description, issuer, icon_url, algorithm, 
	          digits, period, is_favorite, sort_order, created_at, updated_at 
	          FROM totp_secrets WHERE user_id = $1`
	args := []interface{}{userID}

	if favoriteOnly {
		query += " AND is_favorite = true"
	}

	query += " ORDER BY sort_order ASC, id ASC"

	var items []models.TOTPSecret
	if err := h.db.Select(&items, query, args...); err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to fetch TOTP list")
	}

	// 转换为公开信息
	infos := make([]*models.TOTPInfo, len(items))
	for i, item := range items {
		infos[i] = item.ToTOTPInfo()
	}

	return utils.Success(c, map[string]interface{}{
		"total": len(infos),
		"items": infos,
	})
}

// Create 创建 TOTP
func (h *TOTPHandler) Create(c echo.Context) error {
	userID := middleware.GetUserID(c)

	var req models.CreateTOTPRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid request body")
	}

	if err := utils.Validate.Struct(&req); err != nil {
		return utils.ValidationError(c, utils.FormatValidationErrors(err))
	}

	// 验证密钥格式
	if !h.totpService.ValidateBase32Secret(req.Secret) {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidSecret, "invalid secret format")
	}

	// 加密密钥
	encrypted, err := h.totpService.EncryptSecret(req.Secret)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to encrypt secret")
	}

	// 设置默认值
	algorithm := req.Algorithm
	if algorithm == "" {
		algorithm = "SHA1"
	}
	digits := req.Digits
	if digits == 0 {
		digits = 6
	}
	period := req.Period
	if period == 0 {
		period = 30
	}

	// 计算排序
	var maxOrder int
	h.db.QueryRow("SELECT COALESCE(MAX(sort_order), 0) FROM totp_secrets WHERE user_id = $1", userID).Scan(&maxOrder)

	// 插入数据库
	var totp models.TOTPSecret
	err = h.db.QueryRowx(
		`INSERT INTO totp_secrets (user_id, name, description, issuer, secret_encrypted, 
		 algorithm, digits, period, sort_order, is_favorite) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, false) 
		 RETURNING id, name, description, issuer, icon_url, algorithm, 
		 digits, period, is_favorite, sort_order, created_at, updated_at`,
		userID, req.Name, req.Description, req.Issuer, []byte(encrypted),
		algorithm, digits, period, maxOrder+1,
	).StructScan(&totp)

	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to create TOTP")
	}

	return utils.SuccessWithStatus(c, http.StatusCreated, totp.ToTOTPInfo())
}

// Get 获取单个 TOTP
func (h *TOTPHandler) Get(c echo.Context) error {
	userID := middleware.GetUserID(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid id format")
	}

	var totp models.TOTPSecret
	err = h.db.QueryRowx(
		`SELECT id, user_id, name, description, issuer, icon_url, algorithm, 
		 digits, period, is_favorite, sort_order, created_at, updated_at 
		 FROM totp_secrets WHERE id = $1`,
		id,
	).StructScan(&totp)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.Error(c, http.StatusNotFound, utils.ErrTOTPNotFound, "TOTP not found")
		}
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to fetch TOTP")
	}

	// 验证所有权
	if totp.UserID != userID {
		return utils.Error(c, http.StatusForbidden, utils.ErrTOTPAccessDenied, "you don't have permission to access this TOTP")
	}

	return utils.Success(c, totp.ToTOTPInfo())
}

// Update 更新 TOTP
func (h *TOTPHandler) Update(c echo.Context) error {
	userID := middleware.GetUserID(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid id format")
	}

	var req models.UpdateTOTPRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid request body")
	}

	if err := utils.Validate.Struct(&req); err != nil {
		return utils.ValidationError(c, utils.FormatValidationErrors(err))
	}

	// 检查至少有一个字段
	if req.Name == nil && req.Description == nil && req.Issuer == nil && 
	   req.IconURL == nil && req.IsFavorite == nil && req.SortOrder == nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "no fields to update")
	}

	// 查询并验证所有权
	var existing models.TOTPSecret
	err = h.db.QueryRowx("SELECT id, user_id FROM totp_secrets WHERE id = $1", id).StructScan(&existing)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.Error(c, http.StatusNotFound, utils.ErrTOTPNotFound, "TOTP not found")
		}
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to fetch TOTP")
	}

	if existing.UserID != userID {
		return utils.Error(c, http.StatusForbidden, utils.ErrTOTPAccessDenied, "you don't have permission to modify this TOTP")
	}

	// 构建动态更新
	query := "UPDATE totp_secrets SET "
	var args []interface{}
	argCount := 1

	if req.Name != nil {
		query += "name = $" + strconv.Itoa(argCount) + ", "
		args = append(args, *req.Name)
		argCount++
	}
	if req.Description != nil {
		query += "description = $" + strconv.Itoa(argCount) + ", "
		args = append(args, *req.Description)
		argCount++
	}
	if req.Issuer != nil {
		query += "issuer = $" + strconv.Itoa(argCount) + ", "
		args = append(args, *req.Issuer)
		argCount++
	}
	if req.IconURL != nil {
		query += "icon_url = $" + strconv.Itoa(argCount) + ", "
		args = append(args, *req.IconURL)
		argCount++
	}
	if req.IsFavorite != nil {
		query += "is_favorite = $" + strconv.Itoa(argCount) + ", "
		args = append(args, *req.IsFavorite)
		argCount++
	}
	if req.SortOrder != nil {
		query += "sort_order = $" + strconv.Itoa(argCount) + ", "
		args = append(args, *req.SortOrder)
		argCount++
	}

	query += "updated_at = NOW() WHERE id = $" + strconv.Itoa(argCount) + " AND user_id = $" + strconv.Itoa(argCount+1)
	args = append(args, id, userID)

	// 执行更新
	result, err := h.db.Exec(query, args...)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to update TOTP")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return utils.Error(c, http.StatusNotFound, utils.ErrTOTPNotFound, "TOTP not found")
	}

	// 返回更新后的数据
	var updated models.TOTPSecret
	h.db.QueryRowx(
		`SELECT id, name, description, issuer, icon_url, algorithm, 
		 digits, period, is_favorite, sort_order, created_at, updated_at 
		 FROM totp_secrets WHERE id = $1`,
		id,
	).StructScan(&updated)

	return utils.Success(c, updated.ToTOTPInfo())
}

// Delete 删除 TOTP
func (h *TOTPHandler) Delete(c echo.Context) error {
	userID := middleware.GetUserID(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid id format")
	}

	// 删除（同时检查所有权）
	result, err := h.db.Exec(
		"DELETE FROM totp_secrets WHERE id = $1 AND user_id = $2",
		id, userID,
	)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to delete TOTP")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return utils.Error(c, http.StatusNotFound, utils.ErrTOTPNotFound, "TOTP not found")
	}

	return utils.Success(c, nil)
}

// GetCode 获取 TOTP 验证码
func (h *TOTPHandler) GetCode(c echo.Context) error {
	userID := middleware.GetUserID(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid id format")
	}

	// 查询 TOTP（包含加密密钥）
	var totp models.TOTPSecret
	err = h.db.QueryRowx(
		`SELECT id, user_id, secret_encrypted, algorithm, digits, period 
		 FROM totp_secrets WHERE id = $1`,
		id,
	).StructScan(&totp)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.Error(c, http.StatusNotFound, utils.ErrTOTPNotFound, "TOTP not found")
		}
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to fetch TOTP")
	}

	// 验证所有权
	if totp.UserID != userID {
		return utils.Error(c, http.StatusForbidden, utils.ErrTOTPAccessDenied, "you don't have permission to access this TOTP")
	}

	// 解密密钥
	secret, err := h.totpService.DecryptSecret(string(totp.SecretEncrypted))
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrDecryptionFailed, "failed to decrypt secret")
	}

	// 生成验证码
	response, err := h.totpService.GenerateCodeResponse(secret, totp.Algorithm, totp.Digits, totp.Period)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrCodeGeneration, "failed to generate code")
	}

	return utils.Success(c, response)
}

// GetExportData 获取 TOTP 导出数据（用于前端生成二维码）
func (h *TOTPHandler) GetExportData(c echo.Context) error {
	userID := middleware.GetUserID(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, utils.ErrInvalidRequest, "invalid id format")
	}

	// 查询 TOTP（包含加密密钥）
	var totp models.TOTPSecret
	err = h.db.QueryRowx(
		`SELECT id, user_id, name, secret_encrypted, issuer, algorithm, digits, period 
		 FROM totp_secrets WHERE id = $1`, id,
	).StructScan(&totp)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.Error(c, http.StatusNotFound, utils.ErrTOTPNotFound, "TOTP not found")
		}
		return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "failed to fetch TOTP")
	}

	// 验证所有权
	if totp.UserID != userID {
		return utils.Error(c, http.StatusForbidden, utils.ErrTOTPAccessDenied, "you don't have permission to access this TOTP")
	}

	// 解密密钥
	secret, err := h.totpService.DecryptSecret(string(totp.SecretEncrypted))
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, utils.ErrDecryptionFailed, "failed to decrypt secret")
	}

	// 记录导出日志
	h.exportLogService.LogTOTPExport(userID, id, c.RealIP(), c.Request().UserAgent())

	// 返回密钥数据（前端用于生成二维码）
	return utils.Success(c, map[string]interface{}{
		"secret":    secret,
		"name":      totp.Name,
		"issuer":    totp.Issuer,
		"algorithm": totp.Algorithm,
		"digits":    totp.Digits,
		"period":    totp.Period,
	})
}
