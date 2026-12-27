-- 将重置密码作为独立按钮授权，复用已有按钮，避免占用自定义菜单编号
INSERT INTO sys_menu (
  menu_name, parent_id, order_num, path, menu_type, visible, status, perms, icon, create_by, create_time
)
SELECT '重置密码', menu_id, 7, '', 'F', '0', '0', 'system:user:resetPwd', '#', 'admin', NOW(3)
FROM sys_menu
WHERE menu_id = 100 AND perms = 'system:user:list'
  AND NOT EXISTS (
    SELECT 1 FROM sys_menu WHERE parent_id = 100 AND menu_type = 'F' AND perms = 'system:user:resetPwd'
  );

INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id FROM sys_menu
WHERE parent_id = 100 AND menu_type = 'F' AND perms = 'system:user:resetPwd';
