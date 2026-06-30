DELETE FROM event_responses WHERE event_id = 'e_demo';
DELETE FROM events WHERE id = 'e_demo';
DELETE FROM group_members WHERE group_id = 'g_pioneers';
DELETE FROM groups WHERE id = 'g_pioneers';
DELETE FROM comments WHERE id = 'c_1';
DELETE FROM posts WHERE id IN ('p_1', 'p_2');
DELETE FROM followers WHERE follower_id IN ('u_ada', 'u_charles', 'u_alan', 'u_grace') OR following_id IN ('u_ada', 'u_charles', 'u_alan', 'u_grace');
DELETE FROM users WHERE id IN ('u_ada', 'u_charles', 'u_alan', 'u_grace');
