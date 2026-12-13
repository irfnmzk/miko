ALTER TABLE bots ADD COLUMN picture_eyes TEXT NOT NULL DEFAULT 'dot';
ALTER TABLE bots ADD COLUMN picture_mouth TEXT NOT NULL DEFAULT 'smile';
UPDATE bots SET picture_shape = CASE picture_shape WHEN 'rounded' THEN 'squircle' WHEN 'hexagon' THEN 'hex' WHEN 'circle' THEN 'circle' ELSE 'squircle' END;
UPDATE bots SET picture_color = 'blue' WHERE picture_color NOT IN ('blue', 'sky', 'teal', 'green', 'lime', 'amber', 'orange', 'red', 'pink', 'violet', 'indigo', 'slate');
