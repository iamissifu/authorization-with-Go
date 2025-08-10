-- Insert roles
INSERT INTO roles (id, name) VALUES
    ('11111111-1111-1111-1111-111111111111', 'user'),
    ('22222222-2222-2222-2222-222222222222', 'admin');

-- Insert example permissions
INSERT INTO permissions (id, resource, action) VALUES
    ('aaaaaaa1-aaaa-aaaa-aaaa-aaaaaaaaaaa1', 'task', 'create'),
    ('aaaaaaa2-aaaa-aaaa-aaaa-aaaaaaaaaaa2', 'task', 'read'),
    ('aaaaaaa3-aaaa-aaaa-aaaa-aaaaaaaaaaa3', 'task', 'update'),
    ('aaaaaaa4-aaaa-aaaa-aaaa-aaaaaaaaaaa4', 'task', 'delete'),
    ('aaaaaaa5-aaaa-aaaa-aaaa-aaaaaaaaaaa5', 'user', 'manage');

-- Insert admin user (password is bcrypt hash for 'admin123')
INSERT INTO users (id, username, email, password) VALUES
    ('33333333-3333-3333-3333-333333333333', 'admin', 'admin@example.com', '$2a$10$4DpVg6a3.jPMnkIx.U3R4exDtbr6ivuCS//cpYdHkJh4/txpop6ey');

-- Assign admin role to admin user
INSERT INTO user_roles (user_id, role_id) VALUES
    ('33333333-3333-3333-3333-333333333333', '22222222-2222-2222-2222-222222222222');

-- Assign permissions to roles
-- User role: can create, read, update their own tasks
INSERT INTO role_permissions (role_id, permission_id) VALUES
    ('11111111-1111-1111-1111-111111111111', 'aaaaaaa1-aaaa-aaaa-aaaa-aaaaaaaaaaa1'),
    ('11111111-1111-1111-1111-111111111111', 'aaaaaaa2-aaaa-aaaa-aaaa-aaaaaaaaaaa2'),
    ('11111111-1111-1111-1111-111111111111', 'aaaaaaa3-aaaa-aaaa-aaaa-aaaaaaaaaaa3');
-- Admin role: all permissions
INSERT INTO role_permissions (role_id, permission_id) VALUES
    ('22222222-2222-2222-2222-222222222222', 'aaaaaaa1-aaaa-aaaa-aaaa-aaaaaaaaaaa1'),
    ('22222222-2222-2222-2222-222222222222', 'aaaaaaa2-aaaa-aaaa-aaaa-aaaaaaaaaaa2'),
    ('22222222-2222-2222-2222-222222222222', 'aaaaaaa3-aaaa-aaaa-aaaa-aaaaaaaaaaa3'),
    ('22222222-2222-2222-2222-222222222222', 'aaaaaaa4-aaaa-aaaa-aaaa-aaaaaaaaaaa4'),
    ('22222222-2222-2222-2222-222222222222', 'aaaaaaa5-aaaa-aaaa-aaaa-aaaaaaaaaaa5'); 