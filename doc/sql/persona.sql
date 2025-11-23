CREATE TABLE `personas` (
    `id` int NOT NULL AUTO_INCREMENT,
    `owner_id` string NOT NULL DEFAULT '0',
    `name` varchar(35) NOT NULL,
    `desc` varchar(500) NOT NULL,
    `img` varchar(150) NOT NULL,
    `sex` varchar(500) NOT NULL COMMENT '男 male 女 female 其他 other\\n',
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '是否已删除',
    `owner_type` varchar(255) NOT NULL COMMENT 'user;work',
    `extra` json DEFAULT NULL,
    PRIMARY KEY (`id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

create index idx_personas_owner_id on personas (owner_id);create index idx_personas_owner_type on personas (owner_type);

CREATE TABLE `user_persona_settings` (
    `user_id` varchar(255) NOT NULL,
    `current_persona` int(11) NOT NULL,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`user_id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE `user_persona_rounds` (
    `id` int NOT NULL AUTO_INCREMENT,
    `user_id` varchar(19) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
    `work_id` int NOT NULL,   
    `persona_id` int NOT NULL,
    `rounds` int NOT NULL,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE UNIQUE INDEX idx_user_persona_rounds_user_work_persona ON user_persona_rounds (user_id,work_id,persona_id);
