-- 探索模块相关表结构

-- 活动表
CREATE TABLE IF NOT EXISTS `activities` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '活动ID',
  `name` varchar(255) NOT NULL COMMENT '活动名称',
  `icon` varchar(500) DEFAULT NULL COMMENT '活动图标',
  `description` text NOT NULL COMMENT '活动描述',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '活动状态：0-禁用，1-启用，2-暂停',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重',
  `from_time` datetime NOT NULL COMMENT '活动开始时间',
  `to_time` datetime NOT NULL COMMENT '活动结束时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` datetime DEFAULT NULL COMMENT '删除时间',
  `is_deleted` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否删除：0-否，1-是',
  PRIMARY KEY (`id`),
  KEY `idx_status_deleted` (`status`, `is_deleted`),
  KEY `idx_sort` (`sort`),
  KEY `idx_time_range` (`from_time`, `to_time`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='活动表';

-- 横幅表
CREATE TABLE IF NOT EXISTS `banners` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '横幅ID',
  `name` varchar(255) NOT NULL COMMENT '横幅名称',
  `type` varchar(50) NOT NULL COMMENT '横幅类型：home-首页，explore-发现，profile-个人中心等',
  `cover_url` varchar(500) DEFAULT NULL COMMENT '封面图片URL',
  `link_url` varchar(500) DEFAULT NULL COMMENT '跳转链接URL',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '横幅状态：0-禁用，1-启用，2-暂停',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重',
  `from_time` datetime NOT NULL COMMENT '展示开始时间',
  `to_time` datetime NOT NULL COMMENT '展示结束时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` datetime DEFAULT NULL COMMENT '删除时间',
  `is_deleted` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否删除：0-否，1-是',
  PRIMARY KEY (`id`),
  KEY `idx_type_status_deleted` (`type`, `status`, `is_deleted`),
  KEY `idx_sort` (`sort`),
  KEY `idx_time_range` (`from_time`, `to_time`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='横幅表';

-- 活动作品关联表
CREATE TABLE IF NOT EXISTS `activity_works` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '关联ID',
  `activity_id` bigint(20) NOT NULL COMMENT '活动ID',
  `work_id` bigint(20) NOT NULL COMMENT '作品ID',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_activity_work` (`activity_id`, `work_id`),
  KEY `idx_activity_id` (`activity_id`),
  KEY `idx_work_id` (`work_id`),
  KEY `idx_sort` (`sort`),
  CONSTRAINT `fk_activity_works_activity_id` FOREIGN KEY (`activity_id`) REFERENCES `activities` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_activity_works_work_id` FOREIGN KEY (`work_id`) REFERENCES `works` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='活动作品关联表';

-- 插入示例数据
INSERT INTO `activities` (`name`, `description`, `status`, `sort`, `from_time`, `to_time`) VALUES
('新年创作大赛', '迎接新年，展示你的创意作品', 1, 1, '2024-01-01 00:00:00', '2024-12-31 23:59:59'),
('春季摄影展', '捕捉春天的美好瞬间', 1, 2, '2024-03-01 00:00:00', '2024-05-31 23:59:59'),
('数字艺术节', '探索数字艺术的无限可能', 1, 3, '2024-06-01 00:00:00', '2024-08-31 23:59:59');

INSERT INTO `banners` (`name`, `type`, `cover_url`, `link_url`, `status`, `sort`, `from_time`, `to_time`) VALUES
('首页主横幅', 'home', '/images/banners/home_main.jpg', '/explore', 1, 1, '2024-01-01 00:00:00', '2024-12-31 23:59:59'),
('发现页横幅', 'explore', '/images/banners/explore_banner.jpg', '/explore/activities', 1, 1, '2024-01-01 00:00:00', '2024-12-31 23:59:59'),
('个人中心横幅', 'profile', '/images/banners/profile_banner.jpg', '/profile', 1, 1, '2024-01-01 00:00:00', '2024-12-31 23:59:59'); 