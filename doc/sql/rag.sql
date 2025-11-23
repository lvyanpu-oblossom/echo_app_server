
# rag
CREATE TABLE `rag_message_relation` (
  `id` int NOT NULL AUTO_INCREMENT,
  `rag_task_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `message_id` int NOT NULL,
  `status` varchar(10) NOT NULL DEFAULT '',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `started_at` timestamp NULL DEFAULT NULL,
  `failed_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
-- rag_task_id index
CREATE INDEX idx_rag_task_id ON rag_message_relation (rag_task_id);
-- message_id index
CREATE INDEX idx_message_id ON rag_message_relation (message_id);