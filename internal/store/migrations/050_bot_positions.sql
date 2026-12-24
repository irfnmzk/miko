ALTER TABLE bots ADD COLUMN position INTEGER NOT NULL DEFAULT 0;

WITH activity AS (
    SELECT bots.id, bots.owner_id,
        COALESCE(
            (SELECT MAX(julianday(items.updated_at)) FROM items
                WHERE items.session_id = bots.session_id AND items.kind = 'message'
                AND items.role = 'assistant' AND items.text != ''),
            julianday(bots.created_at)
        ) AS last_active
    FROM bots
),
ranked AS (
    SELECT id, ROW_NUMBER() OVER (PARTITION BY owner_id ORDER BY last_active DESC, id) - 1 AS rank
    FROM activity
)
UPDATE bots SET position = (SELECT rank FROM ranked WHERE ranked.id = bots.id);
