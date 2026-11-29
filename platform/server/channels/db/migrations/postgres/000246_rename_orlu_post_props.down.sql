-- 000246 up을 되돌려 orlu_blocks, orlu_blocks_actions 키를 mm_ 이름으로 바꾼다.
UPDATE Posts
SET Props = (Props - 'orlu_blocks') || jsonb_build_object('mm_blocks', Props->'orlu_blocks')
WHERE Props ? 'orlu_blocks';
UPDATE Drafts
SET Props = CASE WHEN Props::jsonb ? 'orlu_blocks'
    THEN ((Props::jsonb - 'orlu_blocks') || jsonb_build_object('mm_blocks', Props::jsonb->'orlu_blocks'))::text
    ELSE Props END
WHERE Props LIKE '%"orlu_blocks"%';
UPDATE ScheduledPosts
SET Props = CASE WHEN Props::jsonb ? 'orlu_blocks'
    THEN ((Props::jsonb - 'orlu_blocks') || jsonb_build_object('mm_blocks', Props::jsonb->'orlu_blocks'))::text
    ELSE Props END
WHERE Props LIKE '%"orlu_blocks"%';
UPDATE Posts
SET Props = (Props - 'orlu_blocks_actions') || jsonb_build_object('mm_blocks_actions', Props->'orlu_blocks_actions')
WHERE Props ? 'orlu_blocks_actions';
UPDATE Drafts
SET Props = CASE WHEN Props::jsonb ? 'orlu_blocks_actions'
    THEN ((Props::jsonb - 'orlu_blocks_actions') || jsonb_build_object('mm_blocks_actions', Props::jsonb->'orlu_blocks_actions'))::text
    ELSE Props END
WHERE Props LIKE '%"orlu_blocks_actions"%';
UPDATE ScheduledPosts
SET Props = CASE WHEN Props::jsonb ? 'orlu_blocks_actions'
    THEN ((Props::jsonb - 'orlu_blocks_actions') || jsonb_build_object('mm_blocks_actions', Props::jsonb->'orlu_blocks_actions'))::text
    ELSE Props END
WHERE Props LIKE '%"orlu_blocks_actions"%';
