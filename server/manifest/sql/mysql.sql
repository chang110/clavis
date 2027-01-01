-- 约定（详见 docs/database.md）：
-- - 本文件只放建表 DDL；种子数据在 server/internal/bootstrap/seed（不要在此写 INSERT）。
-- - 与 sqlite.sql 必须同步修改（表/字段/唯一约束/索引语义一致）；修改后执行 `cd server && go run main.go db:init && gf gen dao`。
-- - 所有建表语句必须幂等（IF NOT EXISTS）；表名统一 cl_ 前缀；字段 snake_case；status 1 启用/0 禁用。

CREATE TABLE IF NOT EXISTS `cl_user` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(64) NOT NULL COMMENT '用户名（唯一）',
  `password` VARCHAR(255) NOT NULL COMMENT 'bcrypt 密码哈希',
  `nickname` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '昵称',
  `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像地址',
  `email` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  `phone` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '手机号',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '软删除时间（NULL 未删除）',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_user_username` UNIQUE (`username`),
  KEY `idx_cl_user_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户';

CREATE TABLE IF NOT EXISTS `cl_role` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(64) NOT NULL COMMENT '角色编码（唯一，如 super_admin）',
  `name` VARCHAR(64) NOT NULL COMMENT '角色名称',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_role_code` UNIQUE (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='角色';

CREATE TABLE IF NOT EXISTS `cl_user_role` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL COMMENT '用户 ID',
  `role_id` BIGINT NOT NULL COMMENT '角色 ID',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_user_role` UNIQUE (`user_id`, `role_id`),
  KEY `idx_cl_user_role_role_id` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户-角色关联';

CREATE TABLE IF NOT EXISTS `cl_menu` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `parent_id` BIGINT NOT NULL DEFAULT 0 COMMENT '父节点 ID，0 为根',
  `type` VARCHAR(16) NOT NULL DEFAULT 'menu' COMMENT '类型：catalog / menu / button',
  `name` VARCHAR(64) NOT NULL COMMENT '路由名（唯一）',
  `path` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '路由路径',
  `component` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '页面组件路径',
  `redirect` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '重定向路径',
  `icon` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '图标',
  `order_no` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `permission` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '权限码 模块:资源:动作',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `hidden` TINYINT NOT NULL DEFAULT 0 COMMENT '是否隐藏菜单',
  `keep_alive` TINYINT NOT NULL DEFAULT 0 COMMENT '是否缓存页面',
  `affix_tab` TINYINT NOT NULL DEFAULT 0 COMMENT '是否固定标签页',
  `forbidden_visible` TINYINT NOT NULL DEFAULT 0 COMMENT '无权限时是否可见',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_menu_name` UNIQUE (`name`),
  KEY `idx_cl_menu_parent_id` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='菜单/按钮';

CREATE TABLE IF NOT EXISTS `cl_role_menu` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `role_id` BIGINT NOT NULL COMMENT '角色 ID',
  `menu_id` BIGINT NOT NULL COMMENT '菜单 ID',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_role_menu` UNIQUE (`role_id`, `menu_id`),
  KEY `idx_cl_role_menu_menu_id` (`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='角色-菜单关联';

CREATE TABLE IF NOT EXISTS `cl_api` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(128) NOT NULL COMMENT '接口名称',
  `method` VARCHAR(16) NOT NULL COMMENT 'HTTP 方法',
  `path` VARCHAR(255) NOT NULL COMMENT '路由模板，如 /api/v1/system/users/{id}',
  `group` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '接口分组',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_api_method_path` UNIQUE (`method`, `path`),
  KEY `idx_cl_api_group` (`group`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='API 权限记录';

CREATE TABLE IF NOT EXISTS `cl_role_api` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `role_id` BIGINT NOT NULL COMMENT '角色 ID',
  `api_id` BIGINT NOT NULL COMMENT 'API ID',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_role_api` UNIQUE (`role_id`, `api_id`),
  KEY `idx_cl_role_api_api_id` (`api_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='角色-API 关联';

CREATE TABLE IF NOT EXISTS `cl_dict_type` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(64) NOT NULL COMMENT '字典编码（唯一）',
  `name` VARCHAR(64) NOT NULL COMMENT '字典名称',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_dict_type_code` UNIQUE (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='字典类型';

CREATE TABLE IF NOT EXISTS `cl_dict_data` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `type_code` VARCHAR(64) NOT NULL COMMENT '字典类型编码',
  `label` VARCHAR(128) NOT NULL COMMENT '显示标签',
  `value` VARCHAR(128) NOT NULL COMMENT '字典值',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_dict_data_type_value` UNIQUE (`type_code`, `value`),
  KEY `idx_cl_dict_data_type_code` (`type_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='字典数据';

CREATE TABLE IF NOT EXISTS `cl_example_article` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(255) NOT NULL COMMENT '标题',
  `category` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '分类',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `author` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '作者',
  `content` TEXT NOT NULL COMMENT '正文',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '软删除时间（NULL 未删除）',
  PRIMARY KEY (`id`),
  KEY `idx_cl_example_article_category` (`category`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='示例文章';
