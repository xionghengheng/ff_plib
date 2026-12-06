-- 付费课包剩余课时（<5节，即0~4节）预警池进出记录表。
-- 同一 uid 允许存在多条历史记录（续费出池后再次降到 0~4 节时新增下一轮记录），
-- 同一时刻一个 uid 最多只有一条 status=1（在池中）的活跃记录。
CREATE TABLE `low_remain_lesson_pool_record` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '记录 ID',
  `uid` BIGINT NOT NULL COMMENT '用户 ID',
  `enter_date` INT NOT NULL COMMENT '入池日期 yyyyMMdd，如 20261206',
  `enter_ts` BIGINT NOT NULL COMMENT '入池时间，Unix 秒',
  `enter_total_cnt` INT NOT NULL DEFAULT 0 COMMENT '入池时有效付费课包总课时（用于区分续费与取消约课）',
  `enter_remain_cnt` INT NOT NULL DEFAULT 0 COMMENT '入池时有效付费课包总剩余课时（0~4）',
  `enter_latest_package_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '入池时最新有效付费课包购买时间，Unix 秒',
  `is_init_stock` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否上线初始化存量：0否（计入每日新增），1是（不计入新增）',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1在池中，2已出池',
  `exit_date` INT NOT NULL DEFAULT 0 COMMENT '出池日期 yyyyMMdd',
  `exit_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '出池时间，Unix 秒',
  `exit_reason` TINYINT NOT NULL DEFAULT 0 COMMENT '出池原因：1续费回升，2无有效付费课包(退费/归0)',
  `coach_id` INT NOT NULL DEFAULT 0 COMMENT '入池时最新有效付费课包归属教练 ID',
  `created_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '创建时间，Unix 秒',
  `updated_ts` BIGINT NOT NULL DEFAULT 0 COMMENT '更新时间，Unix 秒',
  PRIMARY KEY (`id`),
  KEY `idx_enter_date_init` (`enter_date`, `is_init_stock`),
  KEY `idx_status_uid` (`status`, `uid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='付费课包剩余课时(<5节)预警池进出记录';
