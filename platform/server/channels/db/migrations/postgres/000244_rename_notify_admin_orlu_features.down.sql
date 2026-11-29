UPDATE NotifyAdmin
SET RequiredFeature = 'mattermost.feature.' || substr(RequiredFeature, length('orlu.feature.') + 1)
WHERE RequiredFeature LIKE 'orlu.feature.%';
