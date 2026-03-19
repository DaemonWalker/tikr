-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id              SERIAL PRIMARY KEY,
    employee_id     VARCHAR(6) UNIQUE NOT NULL,
    password_hash   VARCHAR(255),              -- bcrypt 哈希，SSO 用户可为空
    
    -- 角色和权限
    role            VARCHAR(20) DEFAULT 'user', -- 'user', 'admin'
    
    -- SSO 预留字段
    sso_provider    VARCHAR(20) DEFAULT 'local', -- 'local', 'oauth2', 'ldap', 'oidc'
    sso_id          VARCHAR(100),               -- 外部系统用户标识
    
    -- 安全字段
    is_active       BOOLEAN DEFAULT TRUE,
    last_login_at   TIMESTAMP,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- TOTP 密钥表
CREATE TABLE IF NOT EXISTS totp_secrets (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- 显示信息
    name            VARCHAR(100) NOT NULL,      -- 显示名称，如 "公司邮箱"
    description     TEXT,                       -- 用户备注
    issuer          VARCHAR(100),               -- 服务商，如 "Google"
    icon_url        VARCHAR(500),               -- 图标 URL 或 base64
    
    -- TOTP 核心数据（AES 加密存储）
    secret_encrypted BYTEA NOT NULL,            -- 加密后的密钥
    
    -- TOTP 参数（通常默认值即可）
    algorithm       VARCHAR(10) DEFAULT 'SHA1', -- 算法: SHA1/SHA256/SHA512
    digits          INTEGER DEFAULT 6,          -- 位数: 6 或 8
    period          INTEGER DEFAULT 30,         -- 周期: 30 秒
    
    -- 排序和管理
    sort_order      INTEGER DEFAULT 0,
    is_favorite     BOOLEAN DEFAULT FALSE,
    
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 登录日志（审计）
CREATE TABLE IF NOT EXISTS login_logs (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER REFERENCES users(id) ON DELETE SET NULL,
    employee_id     VARCHAR(6),                 -- 尝试登录的工号
    ip_address      INET,
    user_agent      TEXT,
    success         BOOLEAN NOT NULL,
    fail_reason     VARCHAR(100),               -- 失败原因
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- SSO 配置表（预留）
CREATE TABLE IF NOT EXISTS sso_configs (
    id              SERIAL PRIMARY KEY,
    provider        VARCHAR(20) UNIQUE NOT NULL, -- 'oauth2', 'oidc', 'saml'
    name            VARCHAR(50) NOT NULL,        -- 显示名称
    config_json     JSONB NOT NULL,              -- 灵活配置参数
    is_enabled      BOOLEAN DEFAULT FALSE,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 管理员操作日志（预留）
CREATE TABLE IF NOT EXISTS admin_logs (
    id              SERIAL PRIMARY KEY,
    admin_id        INTEGER NOT NULL REFERENCES users(id),
    action          VARCHAR(50) NOT NULL,        -- 'reset_password', 'disable_user', etc.
    target_type     VARCHAR(50) NOT NULL,        -- 'user', 'totp'
    target_id       INTEGER NOT NULL,
    old_value       JSONB,
    new_value       JSONB,
    ip_address      INET,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 刷新令牌表（可选，用于撤销功能）
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_jti       VARCHAR(255) UNIQUE NOT NULL,
    expires_at      TIMESTAMP NOT NULL,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_users_employee_id ON users(employee_id);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- 插入默认管理员账号（工号: 000001, 密码: 000001）
-- 注意：生产环境应该修改默认密码
INSERT INTO users (employee_id, password_hash, role, sso_provider, is_active)
VALUES ('000001', '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewKyNiAYMyzJ/I3K', 'admin', 'local', true)
ON CONFLICT (employee_id) DO NOTHING;
CREATE INDEX IF NOT EXISTS idx_totp_secrets_user_id ON totp_secrets(user_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_user_id ON login_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_created_at ON login_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_login_logs_employee_id ON login_logs(employee_id);
CREATE INDEX IF NOT EXISTS idx_admin_logs_admin_id ON admin_logs(admin_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token_jti ON refresh_tokens(token_jti);
