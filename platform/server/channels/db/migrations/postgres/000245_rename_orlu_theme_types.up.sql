-- 저장된 테마 JSON의 "type" 이름을 orlu 이름으로 바꾼다. "Mattermost" 뒤에 바로 따옴표가 와야 하므로 "Mattermost Dark"와 섞이지 않는다.
UPDATE Preferences
SET Value = regexp_replace(
    regexp_replace(Value, '"type"\s*:\s*"Mattermost Dark"', '"type":"Orlu Dark"', 'g'),
    '"type"\s*:\s*"Mattermost"', '"type":"Orlu"', 'g')
WHERE Category = 'theme'
AND Value ~ '"type"\s*:\s*"Mattermost( Dark)?"';
