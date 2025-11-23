CREATE TABLE `followup_push_info` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `last_push_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `push_info` json NOT NULL DEFAULT ('[]'), -- 角色和推送次数 [{"character_id":"xxx","count":1}]
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;