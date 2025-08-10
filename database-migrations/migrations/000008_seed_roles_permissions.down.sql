-- Remove role-permission mappings
DELETE FROM role_permissions WHERE role_id IN ('11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222');
-- Remove user-role mapping
DELETE FROM user_roles WHERE user_id = '33333333-3333-3333-3333-333333333333';
-- Remove admin user
DELETE FROM users WHERE id = '33333333-3333-3333-3333-333333333333';
-- Remove permissions
DELETE FROM permissions WHERE id IN (
    'aaaaaaa1-aaaa-aaaa-aaaa-aaaaaaaaaaa1',
    'aaaaaaa2-aaaa-aaaa-aaaa-aaaaaaaaaaa2',
    'aaaaaaa3-aaaa-aaaa-aaaa-aaaaaaaaaaa3',
    'aaaaaaa4-aaaa-aaaa-aaaa-aaaaaaaaaaa4',
    'aaaaaaa5-aaaa-aaaa-aaaa-aaaaaaaaaaa5'
);
-- Remove roles
DELETE FROM roles WHERE id IN ('11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222'); 