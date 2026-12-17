UPDATE items
SET payload = json_set(payload, '$.state', 'skipped')
WHERE kind = 'approval'
  AND json_extract(payload, '$.proposal') = 1
  AND json_extract(payload, '$.state') = 'pending';
