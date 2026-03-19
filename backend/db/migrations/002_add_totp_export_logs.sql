-- TOTP导出日志表（审计用）
CREATE TABLE IF NOT EXISTS totp_export_logs (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    totp_id         INTEGER NOT NULL REFERENCES totp_secrets(id) ON DELETE CASCADE,
    ip_address      INET,
    user_agent      TEXT,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_totp_export_logs_user_id ON totp_export_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_totp_export_logs_totp_id ON totp_export_logs(totp_id);
CREATE INDEX IF NOT EXISTS idx_totp_export_logs_created_at ON totp_export_logs(created_at);
