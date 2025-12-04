-- ============================================
-- Tunna 数据库初始化脚本回滚
-- ============================================

-- 删除表（按依赖关系逆序删除）
DROP TABLE IF EXISTS project_client_config;
DROP TABLE IF EXISTS project_agent_config;
DROP TABLE IF EXISTS config_global;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS tunnel_responses;
DROP TABLE IF EXISTS tunnel_requests;

