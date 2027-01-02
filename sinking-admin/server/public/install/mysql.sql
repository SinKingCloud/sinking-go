create table if not exists `cloud_configs`
(
    `id`          bigint auto_increment,
    `key`         varchar(128) not null,
    `value`       longtext null default null,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    unique index `uk_key` (`key`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_admins`
(
    `id`          bigint auto_increment,
    `account`     varchar(50) not null,
    `phone`       varchar(20) null default null,
    `email`       varchar(255) null default null,
    `password`    varchar(255) null default null,
    `avatar`      varchar(100) null default null,
    `nick_name`   varchar(50) null default null,
    `status`      smallint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    unique index `uk_account` (`account`),
    index `idx_create_time` (`create_time`),
    index `idx_email` (`email`),
    index `idx_phone` (`phone`),
    index `idx_status` (`status`),
    index `idx_update_time` (`update_time`),
    unique index `uk_phone` ((nullif(phone, ''))),
    unique index `uk_email` ((nullif(email, '')))
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_admin_configs`
(
    `id`          bigint auto_increment,
    `admin_id`    bigint not null,
    `key`         varchar(128) not null,
    `value`       longtext null default null,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    unique index `uk_admin_id_key` (`admin_id`, `key`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_admin_sessions`
(
    `id`          bigint auto_increment,
    `user_id`     bigint not null default 0,
    `token`       varchar(255) not null,
    `device`      varchar(100) null default null,
    `ip`          varchar(64) not null,
    `location`    varchar(100) null default null,
    `expire_time` datetime null default null,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_expire_time` (`expire_time`),
    unique index `uk_token` (`token`),
    index `idx_user_id` (`user_id`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_admin_logs`
(
    `id`          bigint auto_increment,
    `user_id`     bigint not null,
    `request_id`  varchar(128) not null default (''),
    `request_ip`  varchar(128) not null default (''),
    `location`    longtext not null default (''),
    `type`        smallint not null default 0,
    `title`       longtext not null default (''),
    `content`     longtext not null default (''),
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_create_time` (`create_time`),
    index `idx_request_id` (`request_id`),
    index `idx_request_ip` (`request_ip`),
    index `idx_type` (`type`),
    index `idx_user_id_create_time` (`user_id`, `create_time`),
    index `idx_user_id` (`user_id`),
    index `idx_user_id_type` (`user_id`, `type`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_rbac_roles`
(
    `id`          bigint auto_increment,
    `name`        varchar(30) not null,
    `status`      smallint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_status` (`status`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_rbac_user_roles`
(
    `user_id`     bigint not null default 0,
    `role_id`     bigint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`user_id`, `role_id`),
    index `idx_role_id` (`role_id`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_rbac_role_menus`
(
    `role_id`     bigint not null default 0,
    `menu_id`     bigint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`role_id`, `menu_id`),
    index `idx_menu_id` (`menu_id`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_rbac_menus`
(
    `id`          bigint auto_increment,
    `parent_id`   bigint not null default 0,
    `code`        varchar(100) not null,
    `name`        varchar(100) not null,
    `type`        smallint not null default 0,
    `icon`        varchar(30) null default null,
    `sort`        int not null default 0,
    `status`      smallint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_parent_id` (`parent_id`),
    index `idx_status` (`status`),
    index `idx_type` (`type`),
    unique index `uk_code` (`code`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_rbac_menu_permissions`
(
    `menu_id`         bigint not null default 0,
    `permission_code` varchar(100) not null,
    `create_time`     datetime not null default current_timestamp,
    primary key (`menu_id`, `permission_code`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_rbac_permissions`
(
    `id`          bigint auto_increment,
    `name`        varchar(100) not null,
    `code`        varchar(100) not null,
    `path`        varchar(200) not null,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    unique index `uk_code` (`code`),
    index `idx_path` (`path`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_users`
(
    `id`               bigint auto_increment,
    `account`          varchar(50) null default null,
    `phone`            varchar(20) null default null,
    `email`            varchar(255) null default null,
    `password`         varchar(255) null default null,
    `avatar`           varchar(100) null default null,
    `nick_name`        varchar(50) null default null,
    `real_auth_type`   smallint not null default 0,
    `real_auth_status` smallint not null default 0,
    `status`           smallint not null default 0,
    `update_time`      datetime not null default current_timestamp,
    `create_time`      datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_account` (`account`),
    index `idx_create_time` (`create_time`),
    index `idx_email` (`email`),
    index `idx_phone` (`phone`),
    index `idx_real_auth_type` (`real_auth_type`),
    index `idx_real_auth_status` (`real_auth_status`),
    index `idx_status` (`status`),
    index `idx_update_time` (`update_time`),
    unique index `uk_phone` ((nullif(phone, ''))),
    unique index `uk_email` ((nullif(email, ''))),
    unique index `uk_account` ((nullif(account, '')))
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_user_sessions`
(
    `id`          bigint auto_increment,
    `user_id`     bigint not null default 0,
    `token`       varchar(255) not null,
    `device`      varchar(100) null default null,
    `ip`          varchar(64) not null,
    `location`    varchar(100) null default null,
    `expire_time` datetime null default null,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_expire_time` (`expire_time`),
    unique index `uk_token` (`token`),
    index `idx_user_id` (`user_id`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_user_configs`
(
    `id`          bigint auto_increment,
    `user_id`     bigint not null default 0,
    `key`         varchar(128) not null,
    `value`       longtext not null,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_key` (`key`),
    unique index `uk_user_id_key` (`user_id`, `key`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_user_messages`
(
    `id`          bigint auto_increment,
    `user_id`     bigint not null default 0,
    `title`       varchar(200) not null,
    `content`     longtext not null,
    `status`      smallint not null default 0,
    `read_time`   datetime null default null,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_create_time` (`create_time`),
    index `idx_status` (`status`),
    index `idx_user_id` (`user_id`),
    index `idx_user_id_status` (`user_id`, `status`),
    index `idx_read_time` (`read_time`),
    index `idx_update_time` (`update_time`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_user_real_auths`
(
    `id`           bigint auto_increment,
    `user_id`      bigint not null default 0,
    `type`         smallint null default 0,
    `company_name` varchar(200) null default null,
    `company_no`   varchar(200) null default null,
    `card_name`    varchar(200) null default null,
    `card_no`      varchar(200) null default null,
    `files`        longtext null default null,
    `status`       smallint not null default 0,
    `auth_time`    datetime null default null,
    `update_time`  datetime not null default current_timestamp,
    `create_time`  datetime not null default current_timestamp,
    primary key (`id`),
    unique index `uk_user_id` (`user_id`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_tasks`
(
    `id`          bigint auto_increment,
    `name`        varchar(50) not null,
    `type`        smallint not null default 0,
    `spec`        varchar(100) not null,
    `script`      longtext not null,
    `concurrent`  smallint not null default 0,
    `status`      smallint not null default 0,
    `create_time` datetime not null default current_timestamp,
    `update_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_concurrent` (`concurrent`),
    index `idx_status` (`status`),
    index `idx_type` (`type`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_task_logs`
(
    `id`          bigint auto_increment,
    `task_id`     bigint not null default 0,
    `content`     longtext null default null,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_create_time` (`create_time`),
    index `idx_task_id_create_time` (`task_id`, `create_time`),
    index `idx_task_id` (`task_id`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_files`
(
    `id`          bigint auto_increment,
    `channel_id`  bigint not null default 0,
    `scene_id`    bigint not null default 0,
    `name`        varchar(100) null default null,
    `ext`         varchar(100) null default null,
    `hash`        varchar(50) not null,
    `size`        bigint not null default 0,
    `path`        varchar(200) null default null,
    `status`      smallint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_channel_id` (`channel_id`),
    index `idx_create_time` (`create_time`),
    index `idx_ext` (`ext`),
    index `idx_hash` (`hash`),
    index `idx_scene_id` (`scene_id`),
    index `idx_status` (`status`),
    index `idx_update_time` (`update_time`),
    index `idx_path` (`path`),
    unique index `uk_scene_id_hash` (`scene_id`, `hash`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_file_channels`
(
    `id`          bigint auto_increment,
    `type`        smallint not null default 0,
    `name`        varchar(50) not null,
    `config`      longtext null default null,
    `status`      smallint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_create_time` (`create_time`),
    index `idx_status` (`status`),
    index `idx_update_time` (`update_time`),
    index `idx_type` (`type`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_file_scenes`
(
    `id`          bigint auto_increment,
    `name`        varchar(50) not null,
    `max_size`    bigint not null default 0,
    `allow_ext`   varchar(200) null default null,
    `login`       smallint not null default 0,
    `channel_id`  bigint not null default 0,
    `remark`      varchar(50) null default null,
    `status`      smallint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_create_time` (`create_time`),
    index `idx_status` (`status`),
    index `idx_update_time` (`update_time`),
    index `idx_channel_id` (`channel_id`),
    index `idx_login` (`login`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_pay_channels`
(
    `id`          bigint auto_increment,
    `type`        varchar(100) not null,
    `plugin`      smallint not null default 0,
    `name`        varchar(50) not null,
    `config`      longtext null default null,
    `status`      smallint not null default 0,
    `update_time` datetime not null default current_timestamp,
    `create_time` datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_type` (`type`),
    index `idx_create_time` (`create_time`),
    index `idx_status` (`status`),
    index `idx_update_time` (`update_time`),
    index `idx_plugin` (`plugin`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_pay_orders`
(
    `id`            bigint auto_increment,
    `user_id`       bigint not null default 0,
    `channel_id`    bigint not null default 0,
    `name`          varchar(100) not null,
    `type`          smallint not null default 0,
    `extra`         longtext null default null,
    `amount`        decimal(18,2) not null default 0,
    `status`        smallint not null default 0,
    `trade_no`      varchar(64) null default null,
    `pay_amount`    decimal(18,2) not null default 0,
    `refund_amount` decimal(18,2) not null default 0,
    `pay_status`    smallint not null default 0,
    `pay_type`      varchar(32) not null,
    `pay_time`      datetime null default null,
    `expired_time`  datetime not null,
    `complete_time` datetime null default null,
    `update_time`   datetime not null default current_timestamp,
    `create_time`   datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_complete_time` (`complete_time`),
    index `idx_create_time` (`create_time`),
    index `idx_expired_time` (`expired_time`),
    index `idx_trade_no` (`trade_no`),
    index `idx_pay_status` (`pay_status`),
    index `idx_pay_time` (`pay_time`),
    index `idx_status` (`status`),
    index `idx_channel_id` (`channel_id`),
    index `idx_type` (`type`),
    index `idx_update_time` (`update_time`),
    index `idx_user_id` (`user_id`),
    index `idx_channel_id_status_pay_status_expired_time` (`channel_id`, `status`, `pay_status`, `expired_time`),
    index `idx_pay_type` (`pay_type`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_pay_order_logs`
(
    `id`            bigint auto_increment,
    `order_id`      bigint not null default 0,
    `operator_id`   bigint not null default 0,
    `operator_type` bigint not null default 0,
    `type`          smallint not null default 0,
    `content`       varchar(200) null default null,
    `before_info`   longtext null default null,
    `after_info`    longtext null default null,
    `create_time`   datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_create_time` (`create_time`),
    index `idx_operator_id` (`operator_id`),
    index `idx_operator_type` (`operator_type`),
    index `idx_order_id` (`order_id`),
    index `idx_type` (`type`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_pay_balances`
(
    `id`             bigint auto_increment,
    `user_id`        bigint null default null,
    `money`          decimal(18,4) null default null,
    `frozen`         decimal(18,4) null default null,
    `total_recharge` decimal(18,4) not null default 0,
    `total_consume`  decimal(18,4) not null default 0,
    `update_time`    datetime not null default current_timestamp,
    `create_time`    datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_update_time` (`update_time`),
    unique index `uk_user_id` (`user_id`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

create table if not exists `cloud_pay_balance_logs`
(
    `id`            bigint auto_increment,
    `user_id`       bigint null default null,
    `type`          smallint not null default 0,
    `money`         decimal(18,4) not null default 0,
    `money_before`  decimal(18,4) not null default 0,
    `money_after`   decimal(18,4) not null default 0,
    `frozen_before` decimal(18,4) not null default 0,
    `frozen_after`  decimal(18,4) not null default 0,
    `describe`      varchar(200) null default null,
    `create_time`   datetime not null default current_timestamp,
    primary key (`id`),
    index `idx_create_time` (`create_time`),
    index `idx_type` (`type`),
    index `idx_user_id` (`user_id`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_bin;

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
