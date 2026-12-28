-- Day 4 本地联调最小 RBAC 初始化数据
-- 可重复执行且不会覆盖已有用户

INSERT INTO sys_role (
  role_id, role_name, role_key, role_sort, data_scope,
  menu_check_strictly, dept_check_strictly, status, del_flag,
  create_by, create_time, remark
)
SELECT 1, '超级管理员', 'admin', 1, '1', 1, 1, '0', '0', 'admin', NOW(3), 'Day 4 本地联调角色'
WHERE NOT EXISTS (
  SELECT 1 FROM sys_role WHERE role_id = 1
);

INSERT INTO sys_user (
  user_name, nick_name, user_type, password, status, del_flag, create_by, create_time, remark
)
SELECT 'admin', '管理员', '00', '$2a$10$7JB720yubVSZvUI0rEqK/.VqGOZTH.ulu33dHOiBE8ByOhJIrdAu2', '0', '0', 'admin', NOW(3), 'Day 4 本地联调账号'
WHERE NOT EXISTS (
  SELECT 1 FROM sys_user WHERE user_name = 'admin' AND del_flag = '0'
);

INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (1, '系统管理', 0, 1, 'system', NULL, '', '', 1, 0, 'M', '0', '0', NULL, 'setting', 'admin', NOW(3), '系统管理目录'),
  (100, '用户管理', 1, 1, 'user', 'system/user/index', '', 'SystemUser', 1, 0, 'C', '0', '0', 'system:user:list', 'user', 'admin', NOW(3), '用户管理菜单'),
  (101, '角色管理', 1, 2, 'role', 'system/role/index', '', 'SystemRole', 1, 0, 'C', '0', '0', 'system:role:list', 'user-filled', 'admin', NOW(3), '角色管理菜单'),
  (102, '菜单管理', 1, 3, 'menu', 'system/menu/index', '', 'SystemMenu', 1, 0, 'C', '0', '0', 'system:menu:list', 'menu', 'admin', NOW(3), '菜单管理菜单'),
  (1000, '用户查询', 100, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:user:query', '#', 'admin', NOW(3), ''),
  (1001, '用户新增', 100, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:user:add', '#', 'admin', NOW(3), ''),
  (1002, '用户修改', 100, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:user:edit', '#', 'admin', NOW(3), ''),
  (1003, '用户删除', 100, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:user:remove', '#', 'admin', NOW(3), ''),
  (1016, '部门查询', 1, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dept:list', '#', 'admin', NOW(3), ''),
  (1007, '角色查询', 101, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:role:query', '#', 'admin', NOW(3), ''),
  (1008, '角色新增', 101, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:role:add', '#', 'admin', NOW(3), ''),
  (1009, '角色修改', 101, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:role:edit', '#', 'admin', NOW(3), ''),
  (1010, '角色删除', 101, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:role:remove', '#', 'admin', NOW(3), ''),
  (1012, '菜单查询', 102, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:menu:query', '#', 'admin', NOW(3), ''),
  (1013, '菜单新增', 102, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:menu:add', '#', 'admin', NOW(3), ''),
  (1014, '菜单修改', 102, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:menu:edit', '#', 'admin', NOW(3), ''),
  (1015, '菜单删除', 102, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:menu:remove', '#', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

INSERT IGNORE INTO sys_user_role (user_id, role_id)
SELECT user_id, 1 FROM sys_user WHERE user_name = 'admin' AND del_flag = '0';

INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id
FROM sys_menu
WHERE menu_id IN (1, 100, 101, 102, 1000, 1001, 1002, 1003, 1007, 1008, 1009, 1010, 1012, 1013, 1014, 1015, 1016);

-- 修复 PowerShell 管道曾写入的乱码联调数据
UPDATE sys_role
SET role_name = '超级管理员'
WHERE role_id = 1 AND role_key = 'admin' AND role_name REGEXP '^\\?+$';

UPDATE sys_user
SET nick_name = '管理员'
WHERE user_name = 'admin' AND nick_name REGEXP '^\\?+$';

UPDATE sys_menu
SET menu_name = CASE menu_id
  WHEN 1 THEN '系统管理'
  WHEN 100 THEN '用户管理'
  WHEN 101 THEN '角色管理'
  WHEN 102 THEN '菜单管理'
  WHEN 1000 THEN '用户查询'
  WHEN 1001 THEN '用户新增'
  WHEN 1002 THEN '用户修改'
  WHEN 1003 THEN '用户删除'
  WHEN 1007 THEN '角色查询'
  WHEN 1008 THEN '角色新增'
  WHEN 1009 THEN '角色修改'
  WHEN 1010 THEN '角色删除'
  WHEN 1012 THEN '菜单查询'
  WHEN 1013 THEN '菜单新增'
  WHEN 1014 THEN '菜单修改'
  WHEN 1015 THEN '菜单删除'
  WHEN 1016 THEN '部门查询'
END
WHERE menu_id IN (1, 100, 101, 102, 1000, 1001, 1002, 1003, 1007, 1008, 1009, 1010, 1012, 1013, 1014, 1015, 1016)
  AND create_by = 'admin'
  AND menu_name REGEXP '^\\?+$';
