-- 게시물·임시글·예약글 Props의 mm_blocks, mm_blocks_actions 키를 orlu_ 이름으로 바꾼다. 해당 키가 있는 행만 건드린다.
-- Drafts·ScheduledPosts의 Props는 텍스트 컬럼이라 LIKE로 먼저 거르고, 최상위 키일 때만 jsonb로 바꿔 쓴다.
UPDATE Posts
SET Props = (Props - 'mm_blocks') || jsonb_build_object('orlu_blocks', Props->'mm_blocks')
WHERE Props ? 'mm_blocks';
UPDATE Drafts
SET Props = CASE WHEN Props::jsonb ? 'mm_blocks'
    THEN ((Props::jsonb - 'mm_blocks') || jsonb_build_object('orlu_blocks', Props::jsonb->'mm_blocks'))::text
    ELSE Props END
WHERE Props LIKE '%"mm_blocks"%';
UPDATE ScheduledPosts
SET Props = CASE WHEN Props::jsonb ? 'mm_blocks'
    THEN ((Props::jsonb - 'mm_blocks') || jsonb_build_object('orlu_blocks', Props::jsonb->'mm_blocks'))::text
    ELSE Props END
WHERE Props LIKE '%"mm_blocks"%';
UPDATE Posts
SET Props = (Props - 'mm_blocks_actions') || jsonb_build_object('orlu_blocks_actions', Props->'mm_blocks_actions')
WHERE Props ? 'mm_blocks_actions';
UPDATE Drafts
SET Props = CASE WHEN Props::jsonb ? 'mm_blocks_actions'
    THEN ((Props::jsonb - 'mm_blocks_actions') || jsonb_build_object('orlu_blocks_actions', Props::jsonb->'mm_blocks_actions'))::text
    ELSE Props END
WHERE Props LIKE '%"mm_blocks_actions"%';
UPDATE ScheduledPosts
SET Props = CASE WHEN Props::jsonb ? 'mm_blocks_actions'
    THEN ((Props::jsonb - 'mm_blocks_actions') || jsonb_build_object('orlu_blocks_actions', Props::jsonb->'mm_blocks_actions'))::text
    ELSE Props END
WHERE Props LIKE '%"mm_blocks_actions"%';
