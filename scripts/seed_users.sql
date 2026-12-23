INSERT INTO users (username, email, password_hash)
VALUES
    ('ann', 'ann@example.com', convert_to('not-a-real-hash', 'UTF8')),
    ('bob', 'bob@example.com', convert_to('not-a-real-hash', 'UTF8'))
ON CONFLICT DO NOTHING;
