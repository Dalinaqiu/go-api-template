-- 创建数据库
CREATE DATABASE IF NOT EXISTS gbin CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE gbin;

-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_username (username),
    INDEX idx_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 插入示例数据
INSERT INTO users (username, email, password) VALUES 
('admin', 'admin@example.com', 'admin123'),
('testuser', 'test@example.com', 'test123')
ON DUPLICATE KEY UPDATE updated_at = CURRENT_TIMESTAMP;
