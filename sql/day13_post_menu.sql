-- Day 13 岗位管理菜单初始化数据
-- 系统管理 / 岗位管理页面 + 按钮权限
-- 可重复执行且不会覆盖已有数据

INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (104, '岗位管理', 1, 5, 'post', 'system/post/index', '', 'SystemPost', 1, 0, 'C', '0', '0', 'system:post:list', 'postcard', 'admin', NOW(3), '岗位管理菜单'),
  (1040, '岗位查询', 104, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:post:query', '#', 'admin', NOW(3), ''),
  (1041, '岗位新增', 104, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:post:add', '#', 'admin', NOW(3), ''),
  (1042, '岗位修改', 104, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:post:edit', '#', 'admin', NOW(3), ''),
  (1043, '岗位删除', 104, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:post:remove', '#', 'admin', NOW(3), ''),
  (1044, '岗位导出', 104, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:post:export', '#', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 授权给超级管理员角色
INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id
FROM sys_menu
WHERE (menu_id, parent_id, perms) IN (
  (104, 1, 'system:post:list'), (1040, 104, 'system:post:query'),
  (1041, 104, 'system:post:add'), (1042, 104, 'system:post:edit'),
  (1043, 104, 'system:post:remove'), (1044, 104, 'system:post:export')
);
