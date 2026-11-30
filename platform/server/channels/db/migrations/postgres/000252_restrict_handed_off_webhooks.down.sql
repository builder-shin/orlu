DO $$
BEGIN
    LOCK TABLE IncomingWebhooks IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT FROM IncomingWebhooks WHERE CustodyRestricted) THEN
        RAISE EXCEPTION 'handed-off incoming webhooks require restricted execution';
    END IF;
    ALTER TABLE IncomingWebhooks DROP COLUMN CustodyRestricted;
END $$;
