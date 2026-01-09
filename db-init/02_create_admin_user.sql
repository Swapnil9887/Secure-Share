-- Create admin user
INSERT INTO users (id, email, name, password_hash, role, created_at, updated_at, is_active)
VALUES (
    gen_random_uuid(),
    'admin@gmail.com',
    'System Administrator',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',    -- password = 'password'
    'admin',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP,
    true
) ON CONFLICT (email) DO NOTHING;

-- Create user profile for admin
INSERT INTO user_profiles (user_id, full_name, storage_stats, settings)
SELECT id, name, 
    '{"total_used": 0, "original_size": 0, "savings": 0, "savings_percentage": 0}',
    '{"notifications": true, "theme": "dark"}'
FROM users WHERE email = 'admin@gmail.com'
ON CONFLICT (user_id) DO NOTHING;

-- Create user quota for admin
INSERT INTO user_quotas (user_id, max_storage_bytes, used_storage_bytes)
SELECT id, 10485760, 0
FROM users WHERE email = 'admin@gmail.com'
ON CONFLICT (user_id) DO NOTHING;
