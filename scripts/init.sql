-- LingShu SQLite数据库初始化脚本

-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建用户名索引
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);

-- 创建任务表
CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    status VARCHAR(20) DEFAULT 'paused' CHECK (status IN ('active', 'paused', 'stopped')),
    
    -- 信息获取配置
    info_source_type VARCHAR(50) NOT NULL, -- 'rss', 'api', 'web_scraping', 'file'
    info_source_config TEXT NOT NULL, -- JSON格式
    
    -- 内容筛选配置
    filter_enabled BOOLEAN DEFAULT FALSE,
    filter_config TEXT, -- JSON格式
    
    -- 内容处理配置
    processing_enabled BOOLEAN DEFAULT FALSE,
    processing_config TEXT, -- JSON格式
    
    -- 格式输出配置
    output_format VARCHAR(50) DEFAULT 'json', -- 'json', 'markdown', 'html', 'text'
    output_config TEXT, -- JSON格式
    
    -- 内容发布配置
    publish_enabled BOOLEAN DEFAULT FALSE,
    publish_config TEXT, -- JSON格式
    
    -- 调度配置
    schedule_type VARCHAR(20) DEFAULT 'manual', -- 'manual', 'interval', 'cron'
    schedule_config TEXT, -- JSON格式
    
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 创建任务表索引
CREATE INDEX IF NOT EXISTS idx_tasks_user_id ON tasks(user_id);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_schedule_type ON tasks(schedule_type);

-- 创建任务运行记录表
CREATE TABLE IF NOT EXISTS task_runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id INTEGER NOT NULL,
    status VARCHAR(20) DEFAULT 'running' CHECK (status IN ('running', 'success', 'failed')),
    started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    finished_at DATETIME NULL,
    duration_ms INTEGER DEFAULT 0,
    
    -- 执行结果
    items_processed INTEGER DEFAULT 0,
    items_published INTEGER DEFAULT 0,
    error_message TEXT,
    logs TEXT,
    
    -- 执行详情
    execution_details TEXT, -- JSON格式
    
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);

-- 创建任务运行记录表索引
CREATE INDEX IF NOT EXISTS idx_task_runs_task_id ON task_runs(task_id);
CREATE INDEX IF NOT EXISTS idx_task_runs_status ON task_runs(status);
CREATE INDEX IF NOT EXISTS idx_task_runs_started_at ON task_runs(started_at);

-- 创建系统配置表
CREATE TABLE IF NOT EXISTS system_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    config_key VARCHAR(100) NOT NULL UNIQUE,
    config_value TEXT,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建系统配置表索引
CREATE INDEX IF NOT EXISTS idx_system_configs_key ON system_configs(config_key);

-- 插入默认系统配置
INSERT OR IGNORE INTO system_configs (config_key, config_value, description) VALUES
('app_name', 'LingShu', '应用名称'),
('app_version', '1.0.0', '应用版本'),
('max_concurrent_tasks', '10', '最大并发任务数'),
('default_timeout', '300', '默认超时时间（秒）'),
('enable_email_notifications', 'false', '是否启用邮件通知');

-- 创建默认管理员用户（密码: admin123）
INSERT OR IGNORE INTO users (username, password_hash, email) VALUES
('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin@lingshu.com');

-- 创建更新时间触发器
CREATE TRIGGER IF NOT EXISTS update_users_updated_at
    AFTER UPDATE ON users
    FOR EACH ROW
BEGIN
    UPDATE users SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS update_tasks_updated_at
    AFTER UPDATE ON tasks
    FOR EACH ROW
BEGIN
    UPDATE tasks SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS update_system_configs_updated_at
    AFTER UPDATE ON system_configs
    FOR EACH ROW
BEGIN
    UPDATE system_configs SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;