UPDATE Preferences
SET Value = regexp_replace(
    regexp_replace(Value, '"type"\s*:\s*"Orlu Dark"', '"type":"Mattermost Dark"', 'g'),
    '"type"\s*:\s*"Orlu"', '"type":"Mattermost"', 'g')
WHERE Category = 'theme'
AND Value ~ '"type"\s*:\s*"Orlu( Dark)?"';
