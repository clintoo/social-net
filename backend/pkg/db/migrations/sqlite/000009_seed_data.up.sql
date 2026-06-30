-- Insert default users (password hash is bcrypt for "demo")
INSERT INTO users (id, email, password_hash, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_private)
VALUES 
('u_ada', 'ada@fakebook.app', '$2a$10$qIAGQe1eBCTakEZBz7LV/uOrUfirACfsVQK2hOsqqhb5rDNPgn2.y', 'Ada', 'Lovelace', '1815-12-10', 'https://api.dicebear.com/7.x/avataaars/svg?seed=ada', 'ada_love', 'First computer programmer.', 0),
('u_charles', 'charles@fakebook.app', '$2a$10$qIAGQe1eBCTakEZBz7LV/uOrUfirACfsVQK2hOsqqhb5rDNPgn2.y', 'Charles', 'Babbage', '1791-12-26', 'https://api.dicebear.com/7.x/avataaars/svg?seed=charles', 'babbage_c', 'Father of the computer.', 0),
('u_alan', 'alan@fakebook.app', '$2a$10$qIAGQe1eBCTakEZBz7LV/uOrUfirACfsVQK2hOsqqhb5rDNPgn2.y', 'Alan', 'Turing', '1912-06-23', 'https://api.dicebear.com/7.x/avataaars/svg?seed=alan', 'turing_a', 'Father of theoretical computer science and AI.', 1),
('u_grace', 'grace@fakebook.app', '$2a$10$qIAGQe1eBCTakEZBz7LV/uOrUfirACfsVQK2hOsqqhb5rDNPgn2.y', 'Grace', 'Hopper', '1906-12-09', 'https://api.dicebear.com/7.x/avataaars/svg?seed=grace', 'amazing_grace', 'Pioneer of computer programming and compiler designer.', 0);

-- Insert follow relations
INSERT INTO followers (follower_id, following_id, status)
VALUES 
('u_ada', 'u_charles', 'accepted'),
('u_charles', 'u_ada', 'accepted'),
('u_alan', 'u_grace', 'accepted'),
('u_grace', 'u_alan', 'pending');

-- Insert posts
INSERT INTO posts (id, author_id, group_id, text, image_url, privacy, created_at)
VALUES 
('p_1', 'u_ada', NULL, 'Welcome to fakebook — Social, Reimagined! Storing data locally on SQLite, served in Golang and React. 🚀', NULL, 'public', '2026-06-28 12:00:00'),
('p_2', 'u_charles', NULL, 'Just finished drafting the blueprints for the Analytical Engine. Quite excited to see it materialize!', NULL, 'followers', '2026-06-28 12:05:00');

-- Insert comments
INSERT INTO comments (id, post_id, author_id, text, image_url, created_at)
VALUES 
('c_1', 'p_1', 'u_charles', 'Fascinating build, Ada! Reminds me of the punch cards system.', NULL, '2026-06-28 12:10:00');

-- Insert groups
INSERT INTO groups (id, title, description, creator_id, created_at)
VALUES 
('g_pioneers', 'Computer Pioneers', 'A group to discuss early computing hardware, punch card algorithms, and compiler architectures.', 'u_ada', '2026-06-28 10:00:00');

-- Insert group members
INSERT INTO group_members (group_id, user_id, status, invited_by, created_at)
VALUES 
('g_pioneers', 'u_ada', 'owner', NULL, '2026-06-28 10:00:00'),
('g_pioneers', 'u_charles', 'member', 'u_ada', '2026-06-28 10:15:00');

-- Insert group conversation
INSERT INTO conversations (id, kind, title, created_at)
VALUES ('g_pioneers', 'group', 'Computer Pioneers', '2026-06-28 10:00:00');

-- Insert group conversation participants
INSERT INTO conversation_participants (conversation_id, user_id)
VALUES 
('g_pioneers', 'u_ada'),
('g_pioneers', 'u_charles');

-- Insert events
INSERT INTO events (id, group_id, title, description, starts_at, ends_at, location, online, host_id, created_at)
VALUES 
('e_demo', 'g_pioneers', 'Analytical Engine Assembly Demo', 'A live presentation and assembly walkthrough of the mechanical Analytical Engine prototypes.', '2026-07-15 14:00:00', '2026-07-15 16:00:00', 'Royal Institution, London', 0, 'u_charles', '2026-06-28 13:00:00');

-- Insert event responses
INSERT INTO event_responses (event_id, user_id, response)
VALUES 
('e_demo', 'u_ada', 'going');
