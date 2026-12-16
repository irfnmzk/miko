UPDATE computers SET cpus = 2 WHERE machine_id != '' AND cpus <= 0;

UPDATE computers SET memory_mb = 4096 WHERE machine_id != '' AND memory_mb <= 0;
