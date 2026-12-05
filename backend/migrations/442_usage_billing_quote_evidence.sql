-- Existing quotes predate lossless encoding and have no wallet-debit proof.
ALTER TABLE usage_billing_quotes ALTER COLUMN quoted_actual_cost TYPE NUMERIC;
ALTER TABLE usage_billing_quotes
    ADD COLUMN IF NOT EXISTS quote_encoding_version SMALLINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS debited_user_id BIGINT,
    ADD COLUMN IF NOT EXISTS wallet_debit NUMERIC(20,8);

DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'usage_billing_quotes'::regclass AND conname = 'usage_quote_wallet_debit_valid') THEN
        ALTER TABLE usage_billing_quotes ADD CONSTRAINT usage_quote_wallet_debit_valid CHECK (
            (debited_user_id IS NULL AND wallet_debit IS NULL) OR
            (debited_user_id IS NOT NULL AND wallet_debit IS NOT NULL AND wallet_debit > 0 AND wallet_debit < 'Infinity'::numeric)
        );
    END IF;
END $$;
