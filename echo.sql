DROP TABLE IF EXISTS `activities`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `activities` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL,
  `icon` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT NULL,
  `description` varchar(550) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT NULL,
  `status` varchar(55) NOT NULL COMMENT 'active/inactive',
  `sort` int NOT NULL DEFAULT '0',
  `from_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `to_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=43 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `activities_works`
--

DROP TABLE IF EXISTS `activities_works`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `activities_works` (
  `id` int NOT NULL AUTO_INCREMENT,
  `activity_id` int NOT NULL,
  `work_id` int NOT NULL,
  `sort` int NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=196 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `ai_content`
--

DROP TABLE IF EXISTS `ai_content`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `ai_content` (
  `id` int NOT NULL AUTO_INCREMENT,
  `type` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT '',
  `likes` int DEFAULT '0',
  `response` json DEFAULT NULL,
  `create_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `update_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `extra` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci,
  `parent_input_id` int DEFAULT NULL COMMENT '关联的上游输入ID',
  `request` json DEFAULT NULL,
  `model_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `inference_params` json DEFAULT NULL,
  `latency` float DEFAULT '0',
  `applied` tinyint DEFAULT '0',
  `edited` tinyint DEFAULT '0',
  `regenerated` tinyint DEFAULT '0',
  `pre_generate_id` int DEFAULT NULL,
  `token_count` int DEFAULT '0',
  `cost` decimal(10,2) DEFAULT '0.00',
  `completion_tokens` int DEFAULT '0',
  `prompt_tokens` int DEFAULT '0',
  `reasoning_tokens` int DEFAULT '0',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `banners`
--

DROP TABLE IF EXISTS `banners`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `banners` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `type` tinyint NOT NULL COMMENT '0 H5; 1 activity',
  `status` varchar(255) NOT NULL COMMENT 'active, inactive',
  `sort` int NOT NULL DEFAULT '0',
  `cover_url` varchar(255) DEFAULT NULL,
  `activity_id` int DEFAULT NULL,
  `link_url` varchar(255) DEFAULT NULL,
  `from_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `to_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=29 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `conversations`
--

DROP TABLE IF EXISTS `conversations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `conversations` (
  `id` int NOT NULL AUTO_INCREMENT,
  `type` varchar(255) NOT NULL,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `work_id` int NOT NULL,
  `last_message_id` int DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `is_deleted` int NOT NULL DEFAULT '0',
  `deleted_at` timestamp NULL DEFAULT NULL,
  `unread` int DEFAULT '0',
  `persona_id` int NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=716 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `conversations_rounds`
--

DROP TABLE IF EXISTS `conversations_rounds`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `conversations_rounds` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `work_id` int NOT NULL,
  `total_rounds` int NOT NULL DEFAULT '0' COMMENT '已废弃',
  `unlock_rounds` int NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=451 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `followup_push_info`
--

DROP TABLE IF EXISTS `followup_push_info`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `followup_push_info` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `last_push_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `push_info` json NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=17 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `invite_applies`
--

DROP TABLE IF EXISTS `invite_applies`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `invite_applies` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` varchar(100) NOT NULL COMMENT '申请用户ID',
  `email` varchar(200) NOT NULL COMMENT '邮箱地址',
  `purpose` text COMMENT '申请目的',
  `status` enum('pending','approved','declined') DEFAULT 'pending' COMMENT '状态',
  `create_time` bigint NOT NULL COMMENT '申请时间（UTC时间戳）',
  `approve_time` bigint DEFAULT NULL COMMENT '审批时间（UTC时间戳）',
  `decline_reason` text COMMENT '拒绝原因',
  `invite_code` varchar(50) DEFAULT NULL COMMENT '生成的邀请码',
  `reward_config_id` bigint DEFAULT NULL COMMENT '奖励配置ID',
  `used` tinyint(1) DEFAULT '0' COMMENT '是否已使用',
  `used_time` bigint DEFAULT NULL COMMENT '使用时间（UTC时间戳）',
  `used_by` varchar(100) DEFAULT NULL COMMENT '使用者用户ID',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_invite_applies_invite_code` (`invite_code`),
  KEY `idx_invite_applies_email` (`email`),
  KEY `idx_invite_applies_user_id` (`user_id`),
  KEY `idx_invite_applies_status` (`status`),
  KEY `idx_invite_applies_invite_code` (`invite_code`),
  KEY `idx_invite_applies_create_time` (`create_time`)
) ENGINE=InnoDB AUTO_INCREMENT=9 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `personas`
--

DROP TABLE IF EXISTS `personas`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `personas` (
  `id` int NOT NULL AUTO_INCREMENT,
  `owner_id` varchar(255) NOT NULL DEFAULT '0',
  `name` varchar(35) NOT NULL,
  `description` varchar(500) NOT NULL,
  `img` varchar(150) NOT NULL,
  `sex` varchar(500) NOT NULL COMMENT '男 male 女 female 其他 other\\n',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '是否已删除',
  `owner_type` varchar(255) NOT NULL COMMENT 'user;work',
  `extra` json DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_personas_work_id_name` (`owner_id`,`name`),
  KEY `idx_personas_owner_id` (`owner_id`)
) ENGINE=InnoDB AUTO_INCREMENT=909 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `rag_message_relation`
--

DROP TABLE IF EXISTS `rag_message_relation`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `rag_message_relation` (
  `id` int NOT NULL AUTO_INCREMENT,
  `rag_task_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `message_id` int NOT NULL,
  `status` varchar(10) NOT NULL DEFAULT '',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `started_at` timestamp NULL DEFAULT NULL,
  `failed_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4759 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `story_reading_progress`
--

DROP TABLE IF EXISTS `story_reading_progress`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `story_reading_progress` (
  `works_id` int NOT NULL,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `chapter` int NOT NULL,
  `offset` int NOT NULL,
  `create_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`works_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `user_asset_trans`
--

DROP TABLE IF EXISTS `user_asset_trans`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_asset_trans` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` varchar(100) NOT NULL COMMENT '用户ID',
  `asset_type` varchar(50) NOT NULL COMMENT '资产类型',
  `transaction_type` enum('income','expense','freeze','unfreeze') NOT NULL COMMENT '交易类型',
  `amount` int NOT NULL COMMENT '变更数量',
  `balance_before` int NOT NULL COMMENT '变更前余额',
  `balance_after` int NOT NULL COMMENT '变更后余额',
  `source_type` varchar(50) NOT NULL COMMENT '来源类型: invite, purchase, consume, system等',
  `source_id` varchar(100) DEFAULT NULL COMMENT '来源ID（如邀请码、订单ID等）',
  `related_id` varchar(100) DEFAULT NULL COMMENT '关联ID（如conversation_id）',
  `description` text COMMENT '变更描述',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `detail` json DEFAULT NULL COMMENT '详细信息',
  PRIMARY KEY (`id`),
  KEY `idx_user_asset_trans_user_id` (`user_id`),
  KEY `idx_user_asset_trans_asset_type` (`asset_type`),
  KEY `idx_user_asset_trans_transaction_type` (`transaction_type`),
  KEY `idx_user_asset_trans_source_type` (`source_type`),
  KEY `idx_user_asset_trans_related_id` (`related_id`),
  KEY `idx_user_asset_trans_created_at` (`created_at`)
) ENGINE=InnoDB AUTO_INCREMENT=46 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `user_assets`
--

DROP TABLE IF EXISTS `user_assets`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_assets` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` varchar(100) NOT NULL COMMENT '用户ID',
  `asset_type` varchar(50) NOT NULL COMMENT '资产类型: chat_duration, premium_days, credits等',
  `total_amount` int NOT NULL DEFAULT '0' COMMENT '总资产数量',
  `used_amount` int NOT NULL DEFAULT '0' COMMENT '已使用数量',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_assets_user_id_asset_type` (`user_id`,`asset_type`),
  KEY `idx_user_assets_user_id` (`user_id`),
  KEY `idx_user_assets_asset_type` (`asset_type`),
  KEY `idx_user_assets_user_id_asset_type` (`user_id`,`asset_type`)
) ENGINE=InnoDB AUTO_INCREMENT=34 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `user_persona_rounds`
--

DROP TABLE IF EXISTS `user_persona_rounds`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_persona_rounds` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `work_id` int NOT NULL,
  `persona_id` int NOT NULL,
  `rounds` int NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `reputation_level` tinyint DEFAULT '1',
  `reputation_value` tinyint DEFAULT '0',
  `current_bond_relation` varchar(10) DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_persona_rounds_user_work_persona` (`user_id`,`work_id`,`persona_id`)
) ENGINE=InnoDB AUTO_INCREMENT=2906 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `user_persona_settings`
--

DROP TABLE IF EXISTS `user_persona_settings`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_persona_settings` (
  `user_id` varchar(255) NOT NULL,
  `current_persona` int NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `works`
--

DROP TABLE IF EXISTS `works`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `works` (
  `id` int NOT NULL AUTO_INCREMENT,
  `type` varchar(15) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT 'story/character/agent/interact',
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `parent_work_id` int DEFAULT NULL COMMENT '所属的作品id',
  `avatar` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT NULL COMMENT '头像',
  `description` varchar(2000) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0:新创建   1:生成中 2:生成错误 3:生成成功',
  `recommend_status` tinyint DEFAULT '0',
  `additional` json DEFAULT NULL COMMENT '附加信息',
  `detail` json DEFAULT NULL COMMENT '详情信息',
  `detail2` json DEFAULT NULL COMMENT '详情信息2',
  `detail3` json DEFAULT NULL COMMENT '详情信息3',
  `extra` json DEFAULT NULL COMMENT '额外信息，内部数据，用户不可见',
  `text_prompt` longtext,
  `call_prompt` longtext,
  `favorites` int NOT NULL DEFAULT '0' COMMENT '被收藏的用户数',
  `visitors` int NOT NULL DEFAULT '0' COMMENT '被访问的用户数',
  `exposure` int DEFAULT '0',
  `exposure_rate` double DEFAULT '1',
  `author_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '发布者的userID',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NULL DEFAULT NULL,
  `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '是否已删除',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=1336 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `works_favorites`
--

DROP TABLE IF EXISTS `works_favorites`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `works_favorites` (
  `works_id` int NOT NULL,
  `user_id` varchar(19) NOT NULL,
  `favorited_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`works_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `works_messages`
--

DROP TABLE IF EXISTS `works_messages`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `works_messages` (
  `id` int NOT NULL AUTO_INCREMENT,
  `work_id` int NOT NULL,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `role` varchar(10) NOT NULL,
  `content` varchar(10000) NOT NULL,
  `like` tinyint NOT NULL DEFAULT '0',
  `comments` json DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `type` varchar(255) DEFAULT 'text',
  `extra` json DEFAULT NULL,
  `persona_id` int NOT NULL DEFAULT '0',
  `is_deleted` tinyint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=9734 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `works_messages_call`
--

DROP TABLE IF EXISTS `works_messages_call`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `works_messages_call` (
  `id` int NOT NULL AUTO_INCREMENT,
  `work_id` int NOT NULL,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `role` varchar(10) NOT NULL,
  `content` varchar(10000) NOT NULL,
  `like` tinyint NOT NULL DEFAULT '0',
  `comments` json DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=391 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `works_messages_deleted`
--

DROP TABLE IF EXISTS `works_messages_deleted`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `works_messages_deleted` (
  `id` int NOT NULL,
  `work_id` int NOT NULL,
  `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `role` varchar(10) NOT NULL,
  `content` varchar(10000) NOT NULL,
  `like` tinyint NOT NULL DEFAULT '0',
  `comments` json DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `works_messages_log`
--

DROP TABLE IF EXISTS `works_messages_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `works_messages_log` (
  `id` int NOT NULL AUTO_INCREMENT,
  `assistant_msg_id` int NOT NULL,
  `user_msg_id` int DEFAULT NULL,
  `llm_request` longtext NOT NULL,
  `rag_prompt` varchar(2000) DEFAULT '',
  `rag_cost` bigint NOT NULL DEFAULT '0',
  `rag_time` bigint NOT NULL DEFAULT '0',
  `llm_time` bigint NOT NULL DEFAULT '0',
  `input_tokens` int NOT NULL DEFAULT '0',
  `output_tokens` int NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `request_id` varchar(100) DEFAULT '',
  `request_model` varchar(100) DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3451 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
