CREATE TABLE member_spend_limits (
    member_id TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
    harness_id TEXT NOT NULL,
    amount REAL NOT NULL,
    PRIMARY KEY (member_id, harness_id)
);

INSERT INTO member_spend_limits (member_id, harness_id, amount)
SELECT id, 'kiro', credit_limit FROM members WHERE credit_limit > 0;

INSERT INTO member_spend_limits (member_id, harness_id, amount)
SELECT id, 'miko', dollar_limit FROM members WHERE dollar_limit > 0;

ALTER TABLE members DROP COLUMN credit_limit;
ALTER TABLE members DROP COLUMN dollar_limit;

CREATE INDEX turn_costs_by_member_harness ON turn_costs (member_id, harness_id, created_at);
