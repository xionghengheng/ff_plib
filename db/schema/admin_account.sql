-- 管理平台账号。环境变量 ADMIN_USER_NAME 对应的超级管理员不在本表中。
-- 密码只保存加盐摘要，摘要算法由业务层（ff_scan_coach）负责。
CREATE TABLE `admin_account` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '账号 ID',
  `username` VARCHAR(64) NOT NULL COMMENT '登录账号',
  `password_hash` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '密码加盐摘要',
  `password_salt` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '密码盐',
  `role` INT NOT NULL COMMENT '角色：1全量管理，2销售顾问，3交付顾问，4试岗同学',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用，2停用',
  `created_by` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建人账号',
  `created_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '创建时间，Unix 秒',
  `updated_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '更新时间，Unix 秒',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理平台账号';

-- 管理平台角色 tab 访问权限。全量管理角色固定拥有全部权限，不写入本表。
-- 某角色某 tab 没有记录时，业务层使用代码内置的默认权限。
CREATE TABLE `admin_role_tab_permission` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '记录 ID',
  `role` INT NOT NULL COMMENT '角色：2销售顾问，3交付顾问，4试岗同学',
  `tab_key` VARCHAR(64) NOT NULL COMMENT '管理后台 tab 标识',
  `allowed` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否允许访问：0否，1是',
  `updated_by` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '最近修改人账号',
  `created_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '创建时间，Unix 秒',
  `updated_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '更新时间，Unix 秒',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_role_tab_key` (`role`, `tab_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理平台角色 tab 访问权限';
