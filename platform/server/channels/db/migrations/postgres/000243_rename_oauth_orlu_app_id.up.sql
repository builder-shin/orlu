DO $$
BEGIN
IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'oauthapps'
    AND table_schema = current_schema()
    AND column_name = 'mattermostappid'
) THEN
    ALTER TABLE OAuthApps RENAME COLUMN MattermostAppID TO OrluAppID;
END IF;
END $$;
