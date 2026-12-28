-- Day 12 动态表单菜单初始化数据
-- 流程管理目录 + 表单管理页面 + 表单设计/挂载隐藏页 + 按钮权限
-- 可重复执行且不会覆盖已有数据

INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (2000, '流程管理', 0, 6, 'flowable', NULL, '', '', 1, 0, 'M', '0', '0', NULL, 'cascader', 'admin', NOW(3), '流程管理目录'),
  (2001, '表单管理', 2000, 1, 'form', 'flowable/form/index', '', 'FlowForm', 1, 0, 'C', '0', '0', 'flowable:form:list', 'form', 'admin', NOW(3), '动态表单列表页'),
  (2002, '表单设计', 2000, 2, 'form/design', 'flowable/form/design', '', 'FlowFormDesign', 1, 0, 'C', '1', '0', 'flowable:form:edit', 'edit', 'admin', NOW(3), 'JSON 编辑器 + 实时预览（隐藏菜单）'),
  (2003, '表单挂载', 2000, 3, 'form/deploy', 'flowable/form/deploy', '', 'FlowFormDeploy', 1, 0, 'C', '1', '0', 'flowable:form:add', 'link', 'admin', NOW(3), '表单绑定流程定义（隐藏菜单）'),
  (2101, '表单查询', 2001, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:form:query', '#', 'admin', NOW(3), ''),
  (2102, '表单新增', 2001, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:form:add', '#', 'admin', NOW(3), ''),
  (2103, '表单修改', 2001, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:form:edit', '#', 'admin', NOW(3), ''),
  (2104, '表单删除', 2001, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:form:remove', '#', 'admin', NOW(3), ''),
  (2105, '表单导出', 2001, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:form:export', '#', 'admin', NOW(3), ''),
  (2106, '流程定义查询', 2003, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'flowable:definition:list', '#', 'admin', NOW(3), '挂载页选择流程用')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 授权给超级管理员角色
INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id
FROM sys_menu
WHERE menu_id IN (2000, 2001, 2002, 2003, 2101, 2102, 2103, 2104, 2105, 2106);
