CREATE TABLE IF NOT EXISTS `cloud_configs` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `key` VARCHAR(128) NOT NULL,
    `value` LONGTEXT NULL DEFAULT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_key` (`key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_admins` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `account` VARCHAR(50) NOT NULL,
    `phone` VARCHAR(20) NULL DEFAULT NULL,
    `email` VARCHAR(255) NULL DEFAULT NULL,
    `password` VARCHAR(255) NULL DEFAULT NULL,
    `avatar` VARCHAR(100) NULL DEFAULT NULL,
    `nick_name` VARCHAR(50) NULL DEFAULT NULL,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_account` (`account`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_email` (`email`),
    KEY `idx_phone` (`phone`),
    KEY `idx_status` (`status`),
    KEY `idx_update_time` (`update_time`),
    UNIQUE KEY uk_phone ((NULLIF(phone, ''))),
    UNIQUE KEY uk_email ((NULLIF(email, '')))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_admin_configs` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `admin_id` BIGINT NOT NULL,
    `key` VARCHAR(128) NOT NULL,
    `value` LONGTEXT NULL DEFAULT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_admin_id_key` (`admin_id`, `key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_admin_sessions` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL DEFAULT 0,
    `token` VARCHAR(255) NOT NULL,
    `device` VARCHAR(100) NULL DEFAULT NULL,
    `ip` VARCHAR(64) NOT NULL,
    `location` VARCHAR(100) NULL DEFAULT NULL,
    `expire_time` DATETIME NULL DEFAULT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_expire_time` (`expire_time`),
    UNIQUE KEY `uk_token` (`token`),
    KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_admin_logs` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL,
    `request_id` VARCHAR(128) NOT NULL DEFAULT (''),
    `request_ip` VARCHAR(128) NOT NULL DEFAULT (''),
    `location` LONGTEXT NOT NULL DEFAULT (''),
    `type` SMALLINT NOT NULL DEFAULT 0,
    `title` LONGTEXT NOT NULL DEFAULT (''),
    `content` LONGTEXT NOT NULL DEFAULT (''),
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_request_id` (`request_id`),
    KEY `idx_request_ip` (`request_ip`),
    KEY `idx_type` (`type`),
    KEY `idx_user_id_create_time` (`user_id`, `create_time`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_user_id_type` (`user_id`, `type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_rbac_roles` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `name` VARCHAR(30) NOT NULL,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_rbac_user_roles` (
    `user_id` BIGINT NOT NULL DEFAULT 0,
    `role_id` BIGINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`user_id`, `role_id`),
    KEY `idx_role_id` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_rbac_role_menus` (
    `role_id` BIGINT NOT NULL DEFAULT 0,
    `menu_id` BIGINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`role_id`, `menu_id`),
    KEY `idx_menu_id` (`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_rbac_menus` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `parent_id` BIGINT NOT NULL DEFAULT 0,
    `code` VARCHAR(100) NOT NULL,
    `name` VARCHAR(100) NOT NULL,
    `type` SMALLINT NOT NULL DEFAULT 0,
    `icon` VARCHAR(30) NULL DEFAULT NULL,
    `sort` INT NOT NULL DEFAULT 0,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_parent_id` (`parent_id`),
    KEY `idx_status` (`status`),
    KEY `idx_type` (`type`),
    UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_rbac_menu_permissions` (
    `menu_id` BIGINT NOT NULL DEFAULT 0,
    `permission_code` VARCHAR(100) NOT NULL,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`menu_id`, `permission_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_rbac_permissions` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `name` VARCHAR(100) NOT NULL,
    `code` VARCHAR(100) NOT NULL,
    `path` VARCHAR(200) NOT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`),
    KEY `idx_path` (`path`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_users` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `account` VARCHAR(50) NULL DEFAULT NULL,
    `phone` VARCHAR(20) NULL DEFAULT NULL,
    `email` VARCHAR(255) NULL DEFAULT NULL,
    `password` VARCHAR(255) NULL DEFAULT NULL,
    `avatar` VARCHAR(100) NULL DEFAULT NULL,
    `nick_name` VARCHAR(50) NULL DEFAULT NULL,
    `real_auth_type` SMALLINT NOT NULL DEFAULT 0,
    `real_auth_status` SMALLINT NOT NULL DEFAULT 0,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_account` (`account`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_email` (`email`),
    KEY `idx_phone` (`phone`),
    KEY `idx_real_auth_type` (`real_auth_type`),
    KEY `idx_real_auth_status` (`real_auth_status`),
    KEY `idx_status` (`status`),
    KEY `idx_update_time` (`update_time`),
    UNIQUE KEY uk_phone ((NULLIF(phone, ''))),
    UNIQUE KEY uk_email ((NULLIF(email, ''))),
    UNIQUE KEY uk_account ((NULLIF(account, '')))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_user_sessions` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL DEFAULT 0,
    `token` VARCHAR(255) NOT NULL,
    `device` VARCHAR(100) NULL DEFAULT NULL,
    `ip` VARCHAR(64) NOT NULL,
    `location` VARCHAR(100) NULL DEFAULT NULL,
    `expire_time` DATETIME NULL DEFAULT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_expire_time` (`expire_time`),
    UNIQUE KEY `uk_token` (`token`),
    KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_user_configs` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL DEFAULT 0,
    `key` VARCHAR(128) NOT NULL,
    `value` LONGTEXT NOT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_key` (`key`),
    UNIQUE KEY `uk_user_id_key` (`user_id`, `key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_user_messages` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL DEFAULT 0,
    `title` VARCHAR(200) NOT NULL,
    `content` LONGTEXT NOT NULL,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `read_time` DATETIME NULL DEFAULT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_status` (`status`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_user_id_status` (`user_id`, `status`),
    KEY `idx_read_time` (`read_time`),
    KEY `idx_update_time` (`update_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_user_real_auths` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL DEFAULT 0,
    `type` SMALLINT NULL DEFAULT 0,
    `company_name` VARCHAR(200) NULL DEFAULT NULL,
    `company_no` VARCHAR(200) NULL DEFAULT NULL,
    `card_name` VARCHAR(200) NULL DEFAULT NULL,
    `card_no` VARCHAR(200) NULL DEFAULT NULL,
    `files` LONGTEXT NULL DEFAULT NULL,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `auth_time` DATETIME NULL DEFAULT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_tasks` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `name` VARCHAR(50) NOT NULL,
    `type` SMALLINT NOT NULL DEFAULT 0,
    `spec` VARCHAR(100) NOT NULL,
    `script` LONGTEXT NOT NULL,
    `concurrent` SMALLINT NOT NULL DEFAULT 0,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_concurrent` (`concurrent`),
    KEY `idx_status` (`status`),
    KEY `idx_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_task_logs` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `task_id` BIGINT NOT NULL DEFAULT 0,
    `content` LONGTEXT NULL DEFAULT NULL,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_task_id_create_time` (`task_id`, `create_time`),
    KEY `idx_task_id` (`task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_files` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `channel_id` BIGINT NOT NULL DEFAULT 0,
    `scene_id` BIGINT NOT NULL DEFAULT 0,
    `name` VARCHAR(100) NULL DEFAULT NULL,
    `ext` VARCHAR(100) NULL DEFAULT NULL,
    `hash` VARCHAR(50) NOT NULL,
    `size` BIGINT NOT NULL DEFAULT 0,
    `path` VARCHAR(200) NULL DEFAULT NULL,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_channel_id` (`channel_id`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_ext` (`ext`),
    KEY `idx_hash` (`hash`),
    KEY `idx_scene_id` (`scene_id`),
    KEY `idx_status` (`status`),
    KEY `idx_update_time` (`update_time`),
    KEY `idx_path` (`path`),
    UNIQUE KEY `uk_scene_id_hash` (`scene_id`, `hash`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_file_channels` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `type` SMALLINT NOT NULL DEFAULT 0,
    `name` VARCHAR(50) NOT NULL,
    `config` LONGTEXT NULL DEFAULT NULL,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_status` (`status`),
    KEY `idx_update_time` (`update_time`),
    KEY `idx_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_file_scenes` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `name` VARCHAR(50) NOT NULL,
    `max_size` BIGINT NOT NULL DEFAULT 0,
    `allow_ext` VARCHAR(200) NULL DEFAULT NULL,
    `login` SMALLINT NOT NULL DEFAULT 0,
    `channel_id` BIGINT NOT NULL DEFAULT 0,
    `remark` VARCHAR(50) NULL DEFAULT NULL,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_status` (`status`),
    KEY `idx_update_time` (`update_time`),
    KEY `idx_channel_id` (`channel_id`),
    KEY `idx_login` (`login`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_pay_channels` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `type` VARCHAR(100) NOT NULL,
    `plugin` SMALLINT NOT NULL DEFAULT 0,
    `name` VARCHAR(50) NOT NULL,
    `config` LONGTEXT NULL DEFAULT NULL,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_type` (`type`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_status` (`status`),
    KEY `idx_update_time` (`update_time`),
    KEY `idx_plugin` (`plugin`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_pay_orders` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL DEFAULT 0,
    `channel_id` BIGINT NOT NULL DEFAULT 0,
    `name` VARCHAR(100) NOT NULL,
    `type` SMALLINT NOT NULL DEFAULT 0,
    `extra` LONGTEXT NULL DEFAULT NULL,
    `amount` DECIMAL(18,2) NOT NULL DEFAULT 0,
    `status` SMALLINT NOT NULL DEFAULT 0,
    `trade_no` VARCHAR(64) NULL DEFAULT NULL,
    `pay_amount` DECIMAL(18,2) NOT NULL DEFAULT 0,
    `refund_amount` DECIMAL(18,2) NOT NULL DEFAULT 0,
    `pay_status` SMALLINT NOT NULL DEFAULT 0,
    `pay_type` VARCHAR(32) NOT NULL,
    `pay_time` DATETIME NULL DEFAULT NULL,
    `expired_time` DATETIME NOT NULL,
    `complete_time` DATETIME NULL DEFAULT NULL,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_complete_time` (`complete_time`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_expired_time` (`expired_time`),
    KEY `idx_trade_no` (`trade_no`),
    KEY `idx_pay_status` (`pay_status`),
    KEY `idx_pay_time` (`pay_time`),
    KEY `idx_status` (`status`),
    KEY `idx_channel_id` (`channel_id`),
    KEY `idx_type` (`type`),
    KEY `idx_update_time` (`update_time`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_channel_id_status_pay_status_expired_time` (`channel_id`, `status`, `pay_status`, `expired_time`),
    KEY `idx_pay_type` (`pay_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_pay_order_logs` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `order_id` BIGINT NOT NULL DEFAULT 0,
    `operator_id` BIGINT NOT NULL DEFAULT 0,
    `operator_type` BIGINT NOT NULL DEFAULT 0,
    `type` SMALLINT NOT NULL DEFAULT 0,
    `content` VARCHAR(200) NULL DEFAULT NULL,
    `before_info` LONGTEXT NULL DEFAULT NULL,
    `after_info` LONGTEXT NULL DEFAULT NULL,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_operator_id` (`operator_id`),
    KEY `idx_operator_type` (`operator_type`),
    KEY `idx_order_id` (`order_id`),
    KEY `idx_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_pay_balances` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NULL DEFAULT NULL,
    `money` DECIMAL(18,4) NULL DEFAULT NULL,
    `frozen` DECIMAL(18,4) NULL DEFAULT NULL,
    `total_recharge` DECIMAL(18,4) NOT NULL DEFAULT 0,
    `total_consume` DECIMAL(18,4) NOT NULL DEFAULT 0,
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_update_time` (`update_time`),
    UNIQUE KEY `uk_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `cloud_pay_balance_logs` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT NULL DEFAULT NULL,
    `type` SMALLINT NOT NULL DEFAULT 0,
    `money` DECIMAL(18,4) NOT NULL DEFAULT 0,
    `money_before` DECIMAL(18,4) NOT NULL DEFAULT 0,
    `money_after` DECIMAL(18,4) NOT NULL DEFAULT 0,
    `frozen_before` DECIMAL(18,4) NOT NULL DEFAULT 0,
    `frozen_after` DECIMAL(18,4) NOT NULL DEFAULT 0,
    `describe` VARCHAR(200) NULL DEFAULT NULL,
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_create_time` (`create_time`),
    KEY `idx_type` (`type`),
    KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
