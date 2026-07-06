-- Unified followers table with status column (replaces separate follows + follow_requests)
CREATE TABLE IF NOT EXISTS followers (
    follower_id INTEGER NOT NULL,
    following_id INTEGER NOT NULL,
    status TEXT NOT NULL CHECK(status IN ('pending', 'accepted', 'declined')) DEFAULT 'accepted',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (follower_id, following_id),
    FOREIGN KEY (follower_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (following_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Migrate existing accepted follows
INSERT OR IGNORE INTO followers (follower_id, following_id, status, created_at)
SELECT f.follower_id, f.following_id, 'accepted', f.created_at FROM follows f;

-- Migrate existing pending follow requests
INSERT OR IGNORE INTO followers (follower_id, following_id, status, created_at)
SELECT fr.requester_id, fr.target_id, fr.status, fr.created_at FROM follow_requests fr WHERE fr.status = 'pending';
