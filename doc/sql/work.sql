                                                DROP TABLE IF EXISTS `works`;
CREATE TABLE `works` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `author_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '作者的userID',
  `type` varchar(15) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT 'story/character/agent/interact',
  `parent_work_id` int DEFAULT NULL COMMENT '父作品ID',
  `description` varchar(255) DEFAULT NULL COMMENT '描述',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0:新创建   1:生成中 2:生成错误 3:生成成功',
  `avatar` varchar(255) DEFAULT NULL COMMENT '头像',
  `additional` json DEFAULT NULL COMMENT '附加信息',
  `detail` json DEFAULT NULL COMMENT '详情信息',
  `detail2` json DEFAULT NULL COMMENT '详情信息2',
  `detail3` json DEFAULT NULL COMMENT '详情信息3',
  `extra` json DEFAULT NULL COMMENT '额外信息，内部数据，用户不可见',
  `favorites` int NOT NULL DEFAULT '0' COMMENT '被收藏的用户数',
  `visitors` int NOT NULL DEFAULT '0' COMMENT '被访问的用户数',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NULL DEFAULT NULL,
  `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '是否已删除',
  `recommend_status` tinyint NOT NULL DEFAULT '0' COMMENT '推荐状态 0:未推荐 1:已推荐',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
