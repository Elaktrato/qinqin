-- The group dashboard's closed days (#382): once a UTC day is over, its usage
-- totals over the group's members of the time are kept here and never worked
-- out again, so a member who leaves or is removed changes no past day (the
-- chart before and after would otherwise show that one person's days). Only
-- totals: no member, no name (reviewers is a count, so a day's reviews
-- are hidden when only one to three members reviewed). Deleted with the group.
CREATE TABLE group_usage_days (
    group_id INTEGER NOT NULL REFERENCES user_groups (id),
    day TEXT NOT NULL CHECK (length(day) = 10),
    active_users INTEGER NOT NULL CHECK (active_users >= 0),
    reviews INTEGER NOT NULL CHECK (reviews >= 0),
    reviewers INTEGER NOT NULL CHECK (reviewers >= 0),
    PRIMARY KEY (group_id, day)
);
