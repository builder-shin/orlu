UPDATE NotifyAdmin
SET RequiredFeature = 'orlu.feature.' || substr(RequiredFeature, length('mattermost.feature.') + 1)
WHERE RequiredFeature LIKE 'mattermost.feature.%';
