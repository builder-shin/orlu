CREATE UNIQUE INDEX idx_jobs_account_deletion_receipt
    ON jobs ((data->>'receipt_hash')) WHERE type = 'account_deletion';

CREATE UNIQUE INDEX idx_jobs_account_deletion_owner
    ON jobs ((data->>'user_id')) WHERE type = 'account_deletion' AND data->>'user_id' IS NOT NULL;
