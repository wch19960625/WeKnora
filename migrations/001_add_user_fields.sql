-- 国网江西超高压公司智能知识库系统 - 用户表扩展迁移脚本
-- 执行日期: 2026-06-24
-- 说明: 为 users 表添加 account、department、team 字段

-- SQLite 版本
-- 注意: SQLite 不支持 ALTER TABLE ADD COLUMN IF NOT EXISTS，需要先检查

-- 添加 account 字段（登录账号）
ALTER TABLE users ADD COLUMN account VARCHAR(100);

-- 添加 department 字段（部门）
ALTER TABLE users ADD COLUMN department VARCHAR(200);

-- 添加 team 字段（班组）
ALTER TABLE users ADD COLUMN team VARCHAR(200);

-- 创建 account 字段的唯一索引
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_account ON users(account);

-- 创建 department 字段的索引
CREATE INDEX IF NOT EXISTS idx_users_department ON users(department);

-- 创建 team 字段的索引
CREATE INDEX IF NOT EXISTS idx_users_team ON users(team);

-- 将现有用户的 email 复制到 account 字段（如果 account 为空）
UPDATE users SET account = email WHERE account IS NULL OR account = '';

-- PostgreSQL 版本（如果使用 PostgreSQL）
-- ALTER TABLE users ADD COLUMN IF NOT EXISTS account VARCHAR(100);
-- ALTER TABLE users ADD COLUMN IF NOT EXISTS department VARCHAR(200);
-- ALTER TABLE users ADD COLUMN IF NOT EXISTS team VARCHAR(200);
-- CREATE UNIQUE INDEX IF NOT EXISTS idx_users_account ON users(account);
-- CREATE INDEX IF NOT EXISTS idx_users_department ON users(department);
-- CREATE INDEX IF NOT EXISTS idx_users_team ON users(team);
-- UPDATE users SET account = email WHERE account IS NULL OR account = '';
