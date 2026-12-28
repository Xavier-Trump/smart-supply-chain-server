-- Day 19 服务器监控、业务缓存、定时任务与日志，依赖 Day 13 系统监控目录
INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (112, '服务器监控', 2, 4, 'server', 'monitor/server/index', '', 'MonitorServer', 1, 0, 'C', '0', '0', 'monitor:server:list', 'server', 'admin', NOW(3), ''),
  (113, '缓存管理', 2, 5, 'cache', 'monitor/cache/index', '', 'MonitorCache', 1, 0, 'C', '0', '0', 'monitor:cache:list', 'redis', 'admin', NOW(3), ''),
  (1131, '缓存清理', 113, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:cache:remove', '#', 'admin', NOW(3), ''),
  (114, '定时任务', 2, 6, 'job', 'monitor/job/index', '', 'MonitorJob', 1, 0, 'C', '0', '0', 'monitor:job:list', 'job', 'admin', NOW(3), ''),
  (1141, '任务查询', 114, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:job:query', '#', 'admin', NOW(3), ''),
  (1142, '任务新增', 114, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:job:add', '#', 'admin', NOW(3), ''),
  (1143, '任务修改', 114, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:job:edit', '#', 'admin', NOW(3), ''),
  (1144, '任务删除', 114, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:job:remove', '#', 'admin', NOW(3), ''),
  (1145, '状态修改与执行', 114, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:job:changeStatus', '#', 'admin', NOW(3), ''),
  (1146, '任务导出', 114, 6, '', NULL, '', '', 1, 0, 'F', '0', '0', 'monitor:job:export', '#', 'admin', NOW(3), ''),
  (115, '任务日志', 2, 7, 'jobLog', 'monitor/jobLog/index', '', 'MonitorJobLog', 1, 0, 'C', '0', '0', 'monitor:job:list', 'log', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id FROM sys_menu
WHERE (menu_id, parent_id, perms) IN (
  (112, 2, 'monitor:server:list'), (113, 2, 'monitor:cache:list'), (1131, 113, 'monitor:cache:remove'),
  (114, 2, 'monitor:job:list'), (1141, 114, 'monitor:job:query'), (1142, 114, 'monitor:job:add'),
  (1143, 114, 'monitor:job:edit'), (1144, 114, 'monitor:job:remove'), (1145, 114, 'monitor:job:changeStatus'),
  (1146, 114, 'monitor:job:export'), (115, 2, 'monitor:job:list')
);
