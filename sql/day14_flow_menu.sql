-- Day 14 流程前端页面菜单与按钮权限
-- 依赖 day12_form_menu.sql 已创建的流程管理目录 2000
-- 可重复执行，不覆盖已有菜单数据

INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (2004, '流程定义', 2000, 4, 'definition', 'flowable/definition/index', '', 'FlowDefinition', 1, 0, 'C', '0', '0', 'flowable:definition:list', 'list', 'admin', NOW(3), '流程定义列表'),
  (2005, '发起流程', 2000, 5, 'start', 'flowable/start/index', '', 'FlowStart', 1, 0, 'C', '0', '0', 'flowable:instance:start', 'play', 'admin', NOW(3), '发起流程页面'),
  (2006, '我的待办', 2000, 6, 'task/todo', 'flowable/task/todo/index', '', 'FlowTodo', 1, 0, 'C', '0', '0', 'flowable:task:list', 'todo', 'admin', NOW(3), '待办任务列表'),
  (2007, '我的已办', 2000, 7, 'task/finished', 'flowable/task/finished/index', '', 'FlowFinished', 1, 0, 'C', '0', '0', 'flowable:task:list', 'check', 'admin', NOW(3), '已办任务列表'),
  (2008, '我发起的', 2000, 8, 'task/myProcess', 'flowable/task/myProcess/index', '', 'FlowMyProcess', 1, 0, 'C', '0', '0', 'flowable:instance:list', 'history', 'admin', NOW(3), '我发起的流程列表'),
  (2009, '流程详情', 2000, 9, 'task/detail/:instanceId', 'flowable/task/detail/index', '', 'FlowDetail', 1, 1, 'C', '1', '0', 'flowable:instance:query', 'view', 'admin', NOW(3), '流程图与流转记录（隐藏菜单）'),

  (2200, '流程定义查询', 2004, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:definition:query', '#', 'admin', NOW(3), ''),
  (2201, '流程定义导入', 2004, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:definition:import', '#', 'admin', NOW(3), ''),
  (2202, '流程定义修改', 2004, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:definition:edit', '#', 'admin', NOW(3), '激活或挂起流程定义'),
  (2203, '流程定义删除', 2004, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:definition:remove', '#', 'admin', NOW(3), ''),
  (2204, '流程任务查询', 2006, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:task:query', '#', 'admin', NOW(3), ''),
  (2205, '流程实例取消', 2008, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:instance:cancel', '#', 'admin', NOW(3), '撤销或取消流程'),
  (2206, '流程实例删除', 2008, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:instance:remove', '#', 'admin', NOW(3), ''),
  (2207, '流程任务办理', 2006, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:task:complete', '#', 'admin', NOW(3), '通过、驳回、退回、委派、转办、认领及加签')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 仅向超级管理员授权，并核对菜单编号、父菜单和权限标识
INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id
FROM sys_menu
WHERE (menu_id, parent_id, perms) IN (
  (2004, 2000, 'flowable:definition:list'),
  (2005, 2000, 'flowable:instance:start'),
  (2006, 2000, 'flowable:task:list'),
  (2007, 2000, 'flowable:task:list'),
  (2008, 2000, 'flowable:instance:list'),
  (2009, 2000, 'flowable:instance:query'),
  (2200, 2004, 'flowable:definition:query'),
  (2201, 2004, 'flowable:definition:import'),
  (2202, 2004, 'flowable:definition:edit'),
  (2203, 2004, 'flowable:definition:remove'),
  (2204, 2006, 'flowable:task:query'),
  (2205, 2008, 'flowable:instance:cancel'),
  (2206, 2008, 'flowable:instance:remove'),
  (2207, 2006, 'flowable:task:complete')
);
