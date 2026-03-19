package services

import (
	"net"
	"totp-server/db"
)

// ExportLogService 导出日志服务
type ExportLogService struct {
	db *db.DB
}

// NewExportLogService 创建导出日志服务
func NewExportLogService(database *db.DB) *ExportLogService {
	return &ExportLogService{
		db: database,
	}
}

// LogTOTPExport 记录TOTP导出日志
func (s *ExportLogService) LogTOTPExport(userID, totpID int, ipAddress string, userAgent string) error {
	query := `INSERT INTO totp_export_logs (user_id, totp_id, ip_address, user_agent) VALUES ($1, $2, $3, $4)`
	_, err := s.db.Exec(query, userID, totpID, net.ParseIP(ipAddress), userAgent)
	return err
}
