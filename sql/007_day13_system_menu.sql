-- Day 13.4 至 13.6 系统管理、系统监控菜单和按钮权限
-- 先执行 day4_dev_seed.sql 初始化系统管理目录
-- 参数刷新缓存和日志清空复用各自的删除权限

INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (107, '参数设置', 1, 8, 'config', 'system/config/index', '', 'SystemConfig', 1, 0, 'C', '0', '0', 'system:config:list', 'edit', 'admin', NOW(3), '参数设置菜单'),
  (1070, '参数查询', 107, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:config:query', '#', 'admin', NOW(3), ''),
  (1071, '参数新增', 107, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:config:add', '#', 'admin', NOW(3), ''),
  (1072, '参数修改', 107, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:config:edit', '#', 'admin', NOW(3), ''),
  (1073, '参数删除', 107, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:config:remove', '#', 'admin', NOW(3), ''),
  (1074, '参数导出', 107, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:config:export', '#', 'admin', NOW(3), ''),

  (108, '通知公告', 1, 9, 'notice', 'system/notice/index', '', 'SystemNotice', 1, 0, 'C', '0', '0', 'system:notice:list', 'message', 'admin', NOW(3), '通知公告菜单'),
  (1080, '公告查询', 108, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:notice:query', '#', 'admin', NOW(3), ''),
  (1081, '公告新增', 108, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:notice:add', '#', 'admin', NOW(3), ''),
  (1082, '公告修改', 108, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:notice:edit', '#', 'admin', NOW(3), ''),
  (1083, '公告删除', 108, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:notice:remove', '#', 'admin', NOW(3), ''),

  (2, '系统监控', 0, 2, 'monitor', NULL, '', '', 1, 0, 'M', '0', '0', NULL, 'monitor', 'admin', NOW(3), '系统监控目录'),
  (109, '在线用户', 2, 1, 'online', 'monitor/online/index', '', 'MonitorOnline', 1, 0, 'C', '0', '0', 'monitor:online:list', 'online', 'admin', NOW(3), '在线用户菜单'),
  (1090, '单条强退', 109, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:online:forceLogout', '#', 'admin', NOW(3), ''),

  (110, '操作日志', 2, 2, 'operlog', 'monitor/operlog/index', '', 'MonitorOperlog', 1, 0, 'C', '0', '0', 'monitor:operlog:list', 'form', 'admin', NOW(3), '操作日志菜单'),
  (1100, '操作查询', 110, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:operlog:query', '#', 'admin', NOW(3), ''),
  (1101, '操作删除', 110, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:operlog:remove', '#', 'admin', NOW(3), ''),
  (1102, '日志导出', 110, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:operlog:export', '#', 'admin', NOW(3), ''),

  (111, '登录日志', 2, 3, 'logininfor', 'monitor/logininfor/index', '', 'MonitorLogininfor', 1, 0, 'C', '0', '0', 'monitor:logininfor:list', 'logininfor', 'admin', NOW(3), '登录日志菜单'),
  (1111, '登录删除', 111, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:logininfor:remove', '#', 'admin', NOW(3), ''),
  (1112, '日志导出', 111, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:logininfor:export', '#', 'admin', NOW(3), ''),
  (1113, '账户解锁', 111, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:logininfor:unlock', '#', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 仅向超级管理员授权，同时核对菜单编号和权限标识，避免授权给占用相同编号的其他菜单
INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id
FROM sys_menu
WHERE (menu_id = 2 AND parent_id = 0 AND menu_type = 'M' AND path = 'monitor' AND perms IS NULL)
   OR (menu_id, parent_id, perms) IN (
     (107, 1, 'system:config:list'),
     (1070, 107, 'system:config:query'), (1071, 107, 'system:config:add'), (1072, 107, 'system:config:edit'),
     (1073, 107, 'system:config:remove'), (1074, 107, 'system:config:export'),
     (108, 1, 'system:notice:list'),
     (1080, 108, 'system:notice:query'), (1081, 108, 'system:notice:add'),
     (1082, 108, 'system:notice:edit'), (1083, 108, 'system:notice:remove'),
     (109, 2, 'monitor:online:list'), (1090, 109, 'monitor:online:forceLogout'),
     (110, 2, 'monitor:operlog:list'),
     (1100, 110, 'monitor:operlog:query'), (1101, 110, 'monitor:operlog:remove'), (1102, 110, 'monitor:operlog:export'),
     (111, 2, 'monitor:logininfor:list'),
     (1111, 111, 'monitor:logininfor:remove'),
     (1112, 111, 'monitor:logininfor:export'), (1113, 111, 'monitor:logininfor:unlock')
   );
