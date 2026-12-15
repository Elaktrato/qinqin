-- A review's card (#589): the friend "new cards today" number asks, for each
-- card reviewed today, whether it had a valid review before today. Without
-- this index that meant grouping the person's whole review history. Only
-- review events are indexed, and a payload that is not JSON indexes NULL
-- (json_extract would fail on it), exactly the expression the query uses.
CREATE INDEX idx_study_events_review_card ON study_events (
    user_id, workspace_id,
    (CASE WHEN json_valid(payload) THEN json_extract(payload, '$.cardId') END),
    ts
) WHERE type = 'review';
