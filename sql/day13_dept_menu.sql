-- Day 13 部门管理菜单初始化数据
-- 系统管理 / 部门管理页面 + 按钮权限
-- 可重复执行且不会覆盖已有数据

INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (103, '部门管理', 1, 4, 'dept', 'system/dept/index', '', 'SystemDept', 1, 0, 'C', '0', '0', 'system:dept:list', 'tree', 'admin', NOW(3), '部门管理菜单'),
  (1030, '部门查询', 103, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dept:query', '#', 'admin', NOW(3), ''),
  (1031, '部门新增', 103, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dept:add', '#', 'admin', NOW(3), ''),
  (1032, '部门修改', 103, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dept:edit', '#', 'admin', NOW(3), ''),
  (1033, '部门删除', 103, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dept:remove', '#', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 把 Day 4 遗留的部门查询按钮挂到部门管理页面下，1016 不存在时该语句不会生效
UPDATE sys_menu AS button
JOIN sys_menu AS page ON page.menu_id = 103 AND page.component = 'system/dept/index'
SET button.parent_id = page.menu_id
WHERE button.menu_id = 1016 AND button.parent_id = 1
  AND button.menu_type = 'F' AND button.perms = 'system:dept:list';

-- 授权给超级管理员角色
INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id
FROM sys_menu
WHERE (menu_id, parent_id, perms) IN (
  (103, 1, 'system:dept:list'), (1016, 103, 'system:dept:list'),
  (1030, 103, 'system:dept:query'), (1031, 103, 'system:dept:add'),
  (1032, 103, 'system:dept:edit'), (1033, 103, 'system:dept:remove')
);
