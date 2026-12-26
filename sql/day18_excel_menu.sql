-- Day 18 用户导入导出、角色导出按钮，依赖 Day 4 的系统管理菜单
INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (1004, '用户导出', 100, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:user:export', '#', 'admin', NOW(3), ''),
  (1005, '用户导入', 100, 6, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:user:import', '#', 'admin', NOW(3), ''),
  (1011, '角色导出', 101, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:role:export', '#', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id FROM sys_menu
WHERE (menu_id, parent_id, perms) IN (
  (1004, 100, 'system:user:export'), (1005, 100, 'system:user:import'), (1011, 101, 'system:role:export')
);
