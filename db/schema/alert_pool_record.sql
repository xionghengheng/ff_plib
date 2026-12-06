-- 用户预警池通用进出记录表。
-- 按 pool_type 隔离不同预警指标（如 low_remain_lt5 课包剩余<5节、silent_gt7d 沉默>7天等）。
-- 同一 (pool_type, uid) 允许存在多条历史记录（出池后再次满足条件时新增下一轮记录），
-- 同一时刻同一 (pool_type, uid) 最多只有一条 status=1（在池中）的活跃记录。
CREATE TABLE `alert_pool_record` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '记录 ID',
  `pool_type` VARCHAR(64) NOT NULL COMMENT '预警池类型，如 low_remain_lt5 / silent_gt7d',
  `uid` BIGINT NOT NULL COMMENT '用户 ID',
  `enter_date` INT NOT NULL COMMENT '入池日期 yyyyMMdd，如 20261206',
  `enter_ts` BIGINT NOT NULL COMMENT '入池时间，Unix 秒',
  `is_init_stock` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否该指标首次初始化存量：0否（计入每日新增），1是（不计入新增）',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1在池中，2已出池',
  `exit_date` INT NOT NULL DEFAULT 0 COMMENT '出池日期 yyyyMMdd',
  `exit_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '出池时间，Unix 秒',
  `exit_reason` TINYINT NOT NULL DEFAULT 0 COMMENT '出池原因：1条件解除(续费/复课等)，2无有效付费课包(退费/归0)',
  `coach_id` INT NOT NULL DEFAULT 0 COMMENT '入池时最新有效付费课包归属教练 ID',
  `snapshot_json` TEXT COMMENT '入池快照 JSON（各 pool_type 按需存放，如 total_cnt/remain_cnt/last_lesson_ts）',
  `remark` VARCHAR(1000) NOT NULL DEFAULT '' COMMENT '人工跟进备注',
  `updated_by` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '最近人工修改人',
  `created_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '创建时间，Unix 秒',
  `updated_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '更新时间，Unix 秒',
  PRIMARY KEY (`id`),
  KEY `idx_pool_enter_date` (`pool_type`, `enter_date`, `is_init_stock`),
  KEY `idx_pool_status_uid` (`pool_type`, `status`, `uid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户预警池通用进出记录';
