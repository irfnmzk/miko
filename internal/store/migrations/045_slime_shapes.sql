UPDATE bots SET picture_shape = CASE picture_shape
    WHEN 'circle' THEN 'mochi'
    WHEN 'squircle' THEN 'cat'
    WHEN 'hex' THEN 'crown'
    WHEN 'drop' THEN 'drop'
    WHEN 'triangle' THEN 'swirl'
    WHEN 'diamond' THEN 'bunny'
    WHEN 'pill' THEN 'puddle'
    WHEN 'tall' THEN 'peanut'
    WHEN 'flower' THEN 'sprout'
    WHEN 'shield' THEN 'ghost'
    WHEN 'octagon' THEN 'mochi'
    ELSE 'mochi'
END;
