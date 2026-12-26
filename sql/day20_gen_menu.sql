-- Day 20 代码生成器，仅默认授予管理员角色
INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (3, '系统工具', 0, 3, 'tool', NULL, '', '', 1, 0, 'M', '0', '0', NULL, 'tool', 'admin', NOW(3), ''),
  (116, '代码生成', 3, 1, 'gen', 'tool/gen/index', '', 'ToolGen', 1, 0, 'C', '0', '0', 'tool:gen:list', 'code', 'admin', NOW(3), ''),
  (1161, '代码预览', 116, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'tool:gen:preview', '#', 'admin', NOW(3), ''),
  (1162, '代码下载', 116, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'tool:gen:code', '#', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id FROM sys_menu
WHERE (menu_id = 3 AND parent_id = 0 AND path = 'tool')
   OR (menu_id, parent_id, perms) IN (
     (116, 3, 'tool:gen:list'), (1161, 116, 'tool:gen:preview'), (1162, 116, 'tool:gen:code')
   );
