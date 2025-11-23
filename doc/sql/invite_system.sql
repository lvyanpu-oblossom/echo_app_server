-- 邀请系统相关数据库表

-- 邀请申请表
CREATE TABLE invite_applies (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id VARCHAR(100) NOT NULL COMMENT '申请用户ID',
    email VARCHAR(200) NOT NULL COMMENT '邮箱地址',
    purpose TEXT COMMENT '申请目的',
    status ENUM('pending', 'approved', 'declined') DEFAULT 'pending' COMMENT '状态',
    create_time BIGINT NOT NULL COMMENT '申请时间（UTC时间戳）',
    approve_time BIGINT NULL COMMENT '审批时间（UTC时间戳）',
    decline_reason TEXT NULL COMMENT '拒绝原因',
    invite_code VARCHAR(50) NULL COMMENT '生成的邀请码',
    reward_config_id BIGINT NULL COMMENT '奖励配置ID',
    used BOOLEAN DEFAULT FALSE COMMENT '是否已使用',
    used_time BIGINT NULL COMMENT '使用时间（UTC时间戳）',
    used_by VARCHAR(100) NULL COMMENT '使用者用户ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

);

CREATE INDEX idx_invite_applies_email ON invite_applies (email);
CREATE INDEX idx_invite_applies_user_id ON invite_applies (user_id);
CREATE INDEX idx_invite_applies_status ON invite_applies (status);
CREATE INDEX idx_invite_applies_invite_code ON invite_applies (invite_code);
CREATE INDEX idx_invite_applies_create_time ON invite_applies (create_time); 
CREATE UNIQUE INDEX uk_invite_applies_invite_code ON invite_applies (invite_code);
-- 用户资产表
CREATE TABLE user_assets (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id VARCHAR(100) NOT NULL COMMENT '用户ID',
    asset_type VARCHAR(50) NOT NULL COMMENT '资产类型: chat_duration, premium_days, credits等',
    total_amount INT NOT NULL DEFAULT 0 COMMENT '总资产数量',
    used_amount INT NOT NULL DEFAULT 0 COMMENT '已使用数量',
    available_amount INT GENERATED ALWAYS AS (total_amount - used_amount) VIRTUAL COMMENT '可用数量',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_user_assets_user_id ON user_assets (user_id);
    INDEX idx_user_assets_asset_type ON user_assets (asset_type);
    INDEX idx_user_assets_user_id_asset_type ON user_assets (user_id, asset_type);
    UNIQUE KEY uk_user_assets_user_id_asset_type ON user_assets (user_id, asset_type)
);

-- 用户资产变更记录表
CREATE TABLE user_asset_trans (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id VARCHAR(100) NOT NULL COMMENT '用户ID',
    asset_type VARCHAR(50) NOT NULL COMMENT '资产类型',
    transaction_type ENUM('income', 'expense', 'freeze', 'unfreeze') NOT NULL COMMENT '交易类型',
    amount INT NOT NULL COMMENT '变更数量',
    balance_before INT NOT NULL COMMENT '变更前余额',
    balance_after INT NOT NULL COMMENT '变更后余额',
    source_type VARCHAR(50) NOT NULL COMMENT '来源类型: invite, purchase, consume, system等',
    source_id VARCHAR(100) NULL COMMENT '来源ID（如邀请码、订单ID等）',
    related_id VARCHAR(100) NULL COMMENT '关联ID（如conversation_id）',
    description TEXT COMMENT '变更描述',
    detail JSON COMMENT '详细信息',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_user_asset_trans_user_id ON user_asset_trans (user_id);
    INDEX idx_user_asset_trans_asset_type ON user_asset_trans (asset_type);
    INDEX idx_user_asset_trans_transaction_type ON user_asset_trans (transaction_type);
    INDEX idx_user_asset_trans_source_type ON user_asset_trans (source_type);
    INDEX idx_user_asset_trans_related_id ON user_asset_trans (related_id);
    INDEX idx_user_asset_trans_created_at ON user_asset_trans (created_at)
);

-- 插入一些示例数据用于测试
INSERT INTO invite_applications (user_id, email, purpose, status, create_time) VALUES 
('test_user_1', 'test1@example.com', '想要体验AI功能', 'pending', UNIX_TIMESTAMP()),
('test_user_2', 'test2@example.com', '需要使用数字人服务', 'approved', UNIX_TIMESTAMP()),
('test_user_3', 'test3@example.com', '开发测试', 'declined', UNIX_TIMESTAMP());

-- 为已批准的申请添加邀请码
UPDATE invite_applications SET 
    invite_code = 'TEST001', 
    approve_time = UNIX_TIMESTAMP() 
WHERE email = 'test2@example.com';

-- 插入一些用户资产示例数据
INSERT INTO user_assets (user_id, asset_type, total_amount, used_amount) VALUES 
('test_user_1', 'chat_duration', 120, 30),
('test_user_1', 'premium_days', 30, 5),
('test_user_2', 'chat_duration', 60, 0);

-- 插入一些资产变更记录
INSERT INTO user_asset_transactions (user_id, asset_type, transaction_type, amount, balance_before, balance_after, source_type, source_id, description) VALUES 
('test_user_1', 'chat_duration', 'income', 60, 0, 60, 'invite', 'INV001', '邀请码奖励'),
('test_user_1', 'chat_duration', 'income', 60, 60, 120, 'invite', 'INV002', '邀请码奖励'),
('test_user_1', 'chat_duration', 'expense', 30, 120, 90, 'consume', 'conv_123', '对话消费');
