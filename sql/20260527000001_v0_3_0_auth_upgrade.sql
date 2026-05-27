-- +goose Up

-- ============================================================
-- v0.3.0 Auth Upgrade: 支持仅手机号 / 仅邮箱 / 混合注册
-- ============================================================
--
-- 迁移前请先执行以下检查 SQL，确认无重复数据：
--
--   SELECT mobile, COUNT(*) AS cnt
--     FROM account
--    WHERE mobile != '' AND is_deleted = 0
--    GROUP BY mobile HAVING cnt > 1;
--
--   SELECT email, COUNT(*) AS cnt
--     FROM account
--    WHERE email != '' AND is_deleted = 0
--    GROUP BY email HAVING cnt > 1;
--
-- 如有重复行，请先手动处理后再执行迁移。
-- ============================================================

-- 使用 GENERATED COLUMN + UNIQUE INDEX 实现条件唯一约束：
--   mobile/email 为空串时 → 生成列值为 NULL → UNIQUE 允许多个 NULL
--   mobile/email 非空时 → 生成列保留原值 → UNIQUE 约束生效

-- +goose StatementBegin
ALTER TABLE account
    ADD COLUMN `mobile_unique` VARCHAR(20) GENERATED ALWAYS AS (NULLIF(mobile, '')) STORED AFTER `mobile`,
    ADD COLUMN `email_unique` VARCHAR(100) GENERATED ALWAYS AS (NULLIF(email, '')) STORED AFTER `email`,
    ADD UNIQUE INDEX `uk_account_mobile` (`mobile_unique`),
    ADD UNIQUE INDEX `uk_account_email` (`email_unique`);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE account
    DROP INDEX `uk_account_email`,
    DROP INDEX `uk_account_mobile`,
    DROP COLUMN `email_unique`,
    DROP COLUMN `mobile_unique`;
-- +goose StatementEnd
