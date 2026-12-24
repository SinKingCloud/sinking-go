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

INSERT INTO cloud_rbac_menus (id, parent_id, code, name, type, icon, sort, status) VALUES
    -- 目录
    (56, 0, 'admin.web', '网站管理', 0, 'GlobalOutlined', 3, 0),
    (1, 0, 'admin.service', '业务管理', 0, 'ProductOutlined', 2, 1),
    (2, 0, 'admin.system', '系统管理', 0, 'AppstoreOutlined', 1, 0),

    -- 页面
    (57, 56, 'admin.web.user', '用户管理', 1, '•', 0, 0),
    (58, 56, 'admin.web.order', '订单管理', 1, '•', 0, 0),
    (3, 2, 'admin.system.master', '员工管理', 1, '•', 0, 0),
    (4, 2, 'admin.system.role', '角色管理', 1, '•', 0, 0),
    (5, 2, 'admin.system.permission', '权限管理', 1, '•', 0, 0),
    (6, 2, 'admin.system.menu', '菜单管理', 1, '•', 0, 0),
    (7, 2, 'admin.system.cron', '任务管理', 1, '•', 0, 0),
    (8, 2, 'admin.system.storage', '存储管理', 1, '•', 0, 0),
    (9, 2, 'admin.system.pay', '支付管理', 1, '•', 0, 0),
    (35, 2, 'admin.system.config', '系统设置', 1, '•', 0, 0),

    -- 用户管理
    (59, 57, 'admin.web.user:list', '用户列表', 2, '0', 0, 0),
    (60, 57, 'admin.web.user:session', '登录会话', 2, '0', 0, 0),
    (61, 57, 'admin.web.user:logout', '注销会话', 2, '0', 0, 0),
    (62, 57, 'admin.web.user:update', '编辑账户', 2, '0', 0, 0),
    (63, 57, 'admin.web.user:certificate', '实名信息', 2, '0', 0, 0),
    (64, 57, 'admin.web.user.balance.operate', '财务操作', 2, '', 0, 0),
    (65, 57, 'admin.web.user.balance.log', '财务明细', 2, '', 0, 0),
    (66, 57, 'admin.web.user.balance.info', '财务信息', 2, '', 0, 0),

    -- 订单管理
    (67, 58, 'admin.web.order:list', '订单列表', 2, '', 0, 0),
    (68, 58, 'admin.web.order:info', '订单详情', 2, '', 0, 0),
    (69, 58, 'admin.web.order:clear', '订单清理', 2, '', 0, 0),
    (70, 58, 'admin.web.order:deliver', '订单发货', 2, '', 0, 0),
    (71, 58, 'admin.web.order:refound', '订单退款', 2, '', 0, 0),

    -- 员工管理
    (14, 3, 'admin.system.master:create', '创建账户', 2, '0', 0, 0),
    (15, 3, 'admin.system.master:update', '更新账户', 2, '0', 0, 0),
    (16, 3, 'admin.system.master:delete', '删除账户', 2, '0', 0, 0),
    (17, 3, 'admin.system.master:session', '查看会话', 2, '0', 0, 0),
    (18, 3, 'admin.system.master:logout', '注销会话', 2, '0', 0, 0),
    (34, 3, 'admin.system.master:list', '员工列表', 2, '0', 0, 0),
    (55, 3, 'admin.system.master:role', '分配角色', 2, '0', 0, 0),
    (72, 3, 'admin.system.master:log', '操作日志', 2, '', 0, 0),

    -- 角色管理
    (24, 4, 'admin.system.role:list', '角色列表', 2, '0', 0, 0),
    (25, 4, 'admin.system.role:create', '创建角色', 2, '0', 0, 0),
    (26, 4, 'admin.system.role:update', '编辑角色', 2, '0', 0, 0),
    (27, 4, 'admin.system.role:delete', '删除角色', 2, '0', 0, 0),

    -- 权限管理
    (20, 5, 'admin.system.permission:list', '权限列表', 2, '0', 0, 0),
    (21, 5, 'admin.system.permission:create', '创建权限', 2, '0', 0, 0),
    (22, 5, 'admin.system.permission:update', '编辑权限', 2, '0', 0, 0),
    (23, 5, 'admin.system.permission:delete', '删除权限', 2, '0', 0, 0),

    -- 菜单管理
    (10, 6, 'admin.system.menu:list', '菜单列表', 2, '0', 0, 0),
    (11, 6, 'admin.system.menu:controls', '控件列表', 2, '0', 0, 0),
    (12, 6, 'admin.system.menu:update', '编辑数据', 2, '0', 0, 0),
    (13, 6, 'admin.system.menu:create', '创建数据', 2, '0', 0, 0),
    (19, 6, 'admin.system.menu:delete', '删除数据', 2, '0', 0, 0),

    -- 任务管理
    (28, 7, 'admin.system.cron:list', '任务列表', 2, '0', 0, 0),
    (29, 7, 'admin.system.cron:update', '编辑任务', 2, '0', 0, 0),
    (30, 7, 'admin.system.cron:create', '创建任务', 2, '0', 0, 0),
    (31, 7, 'admin.system.cron:delete', '删除任务', 2, '0', 0, 0),
    (32, 7, 'admin.system.cron:run', '执行任务', 2, '0', 0, 0),
    (33, 7, 'admin.system.cron:log', '任务日志', 2, '0', 0, 0),

    -- 存储管理
    (44, 8, 'admin.system.storage.file:list', '文件列表', 2, '0', 0, 0),
    (45, 8, 'admin.system.storage.scene:list', '场景列表', 2, '0', 0, 0),
    (46, 8, 'admin.system.storage.scene:create', '创建场景', 2, '0', 0, 0),
    (47, 8, 'admin.system.storage.scene:update', '更新场景', 2, '0', 0, 0),
    (48, 8, 'admin.system.storage.scene:delete', '删除场景', 2, '0', 0, 0),
    (49, 8, 'admin.system.storage.channel:list', '通道列表', 2, '0', 0, 0),
    (50, 8, 'admin.system.storage.channel:create', '创建通道', 2, '0', 0, 0),
    (51, 8, 'admin.system.storage.channel:update', '更新通道', 2, '0', 0, 0),
    (52, 8, 'admin.system.storage.channel:delete', '删除通道', 2, '0', 0, 0),
    (53, 8, 'admin.system.storage.file:update', '修改文件', 2, '0', 0, 0),
    (54, 8, 'admin.system.storage.file:delete', '删除文件', 2, '0', 0, 0),

    -- 支付管理
    (36, 9, 'admin.system.pay:list', '通道列表', 2, '0', 0, 0),
    (37, 9, 'admin.system.pay:create', '创建通道', 2, '', 0, 0),
    (38, 9, 'admin.system.pay:update', '更新通道', 2, '0', 0, 0),
    (39, 9, 'admin.system.pay:delete', '删除通道', 2, '0', 0, 0),

    -- 系统设置
    (40, 35, 'admin.system.config:web', '网站配置', 2, '0', 0, 0),
    (41, 35, 'admin.system.config:ui', '界面配置', 2, '0', 0, 0),
    (42, 35, 'admin.system.config:aliyun', '阿里云配置', 2, '0', 0, 0),
    (43, 35, 'admin.system.config:pay', '支付配置', 2, '0', 0, 0);

INSERT INTO cloud_rbac_menu_permissions (menu_id, permission_code) VALUES
    -- 用户管理
    (59, 'admin:user:list'),
    (60, 'admin:user:session'),
    (61, 'admin:user:logout'),
    (62, 'admin:user:update'),
    (63, 'admin:user:certificate'),
    (64, 'admin:pay:balance:info'),
    (64, 'admin:pay:balance:operate'),
    (65, 'admin:pay:balance:log'),
    (66, 'admin:pay:balance:info'),

    -- 订单管理
    (67, 'admin:pay:order:list'),
    (68, 'admin:pay:log:info'),
    (68, 'admin:pay:log:list'),
    (68, 'admin:pay:order:info'),
    (69, 'admin:pay:order:clear'),
    (70, 'admin:pay:order:deliver'),
    (71, 'admin:pay:order:refound'),

    -- 员工管理
    (14, 'admin:master:create'),
    (15, 'admin:master:update'),
    (16, 'admin:master:delete'),
    (17, 'admin:master:session'),
    (18, 'admin:master:logout'),
    (34, 'admin:master:list'),
    (55, 'admin:master:role'),
    (72, 'admin:master:log'),

    -- 角色管理
    (24, 'admin:role:list'),
    (25, 'admin:role:create'),
    (25, 'admin:role:menu'),
    (26, 'admin:role:info'),
    (26, 'admin:role:menu'),
    (26, 'admin:role:update'),
    (27, 'admin:role:delete'),

    -- 权限管理
    (20, 'admin:permission:list'),
    (21, 'admin:permission:create'),
    (22, 'admin:permission:update'),
    (23, 'admin:permission:delete'),

    -- 菜单管理
    (10, 'admin:menu:info'),
    (10, 'admin:menu:list'),
    (11, 'admin:menu:controls'),
    (11, 'admin:menu:info'),
    (11, 'admin:menu:list'),
    (12, 'admin:menu:info'),
    (12, 'admin:menu:update'),
    (13, 'admin:menu:create'),
    (19, 'admin:menu:delete'),

    -- 任务管理
    (28, 'admin:cron:list'),
    (29, 'admin:cron:info'),
    (29, 'admin:cron:update'),
    (30, 'admin:cron:create'),
    (31, 'admin:cron:delete'),
    (32, 'admin:cron:run'),
    (33, 'admin:cron:log'),

    -- 存储管理
    (44, 'admin:storage:file:list'),
    (45, 'admin:storage:scene:list'),
    (46, 'admin:storage:scene:create'),
    (47, 'admin:storage:scene:update'),
    (48, 'admin:storage:scene:delete'),
    (49, 'admin:storage:channel:list'),
    (50, 'admin:storage:channel:create'),
    (51, 'admin:storage:channel:info'),
    (51, 'admin:storage:channel:update'),
    (52, 'admin:storage:channel:delete'),
    (53, 'admin:storage:file:update'),
    (54, 'admin:storage:file:delete'),

    -- 支付管理
    (36, 'admin:pay:channel:list'),
    (37, 'admin:pay:channel:create'),
    (38, 'admin:pay:channel:info'),
    (38, 'admin:pay:channel:update'),
    (39, 'admin:pay:channel:delete'),

    -- 系统设置
    (40, 'admin:config:web'),
    (41, 'admin:config:ui'),
    (42, 'admin:config:aliyun'),
    (43, 'admin:pay:config');
