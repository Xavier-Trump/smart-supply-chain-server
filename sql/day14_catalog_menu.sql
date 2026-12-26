-- Day 14.7 流程表达式与监听器管理菜单初始化数据
-- 后端启动时自动创建 sys_expression 和 sys_listener 两张表
-- 依赖 day12_form_menu.sql 已创建的流程管理目录 2000
-- 可重复执行，不覆盖已有菜单数据

-- 按字典类型和键值补齐选项，保留已有编号及自定义标签
INSERT INTO sys_dict_type (dict_name, dict_type, status, create_by, create_time)
VALUES
  ('表达式类型', 'exp_data_type', '0', 'admin', NOW(3)),
  ('监听类型', 'sys_listener_type', '0', 'admin', NOW(3)),
  ('监听值类型', 'sys_listener_value_type', '0', 'admin', NOW(3))
ON DUPLICATE KEY UPDATE dict_id = dict_id;

INSERT INTO sys_dict_data (dict_type, dict_sort, dict_label, dict_value, list_class, is_default, status, create_by, create_time)
SELECT seed.dict_type, seed.dict_sort, seed.dict_label, seed.dict_value, 'default', 'N', '0', 'admin', NOW(3)
FROM (
  SELECT 'exp_data_type' AS dict_type, 1 AS dict_sort, '系统指定' AS dict_label, 'fixed' AS dict_value
  UNION ALL SELECT 'exp_data_type', 2, '动态选择', 'dynamic'
  UNION ALL SELECT 'sys_listener_type', 1, '任务监听', '1'
  UNION ALL SELECT 'sys_listener_type', 2, '执行监听', '2'
  UNION ALL SELECT 'sys_listener_value_type', 1, 'Java 类', 'classListener'
  UNION ALL SELECT 'sys_listener_value_type', 2, '表达式', 'expressionListener'
  UNION ALL SELECT 'sys_listener_value_type', 3, '代理表达式', 'delegateExpressionListener'
) AS seed
WHERE NOT EXISTS (
  SELECT 1 FROM sys_dict_data d
  WHERE d.dict_type = seed.dict_type AND d.dict_value = seed.dict_value
);

INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (2010, '流程表达式', 2000, 10, 'expression', 'system/expression/index', '', 'FlowExpression', 1, 0, 'C', '0', '0', 'system:expression:list', 'form', 'admin', NOW(3), '流程表达式管理'),
  (2011, '流程监听器', 2000, 11, 'listener', 'system/listener/index', '', 'FlowListener', 1, 0, 'C', '0', '0', 'system:listener:list', 'bug', 'admin', NOW(3), '流程监听器管理'),

  (2210, '表达式查询', 2010, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:expression:query', '#', 'admin', NOW(3), ''),
  (2211, '表达式新增', 2010, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:expression:add', '#', 'admin', NOW(3), ''),
  (2212, '表达式修改', 2010, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:expression:edit', '#', 'admin', NOW(3), ''),
  (2213, '表达式删除', 2010, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:expression:remove', '#', 'admin', NOW(3), ''),
  (2214, '表达式导出', 2010, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:expression:export', '#', 'admin', NOW(3), ''),
  (2215, '监听器查询', 2011, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:listener:query', '#', 'admin', NOW(3), ''),
  (2216, '监听器新增', 2011, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:listener:add', '#', 'admin', NOW(3), ''),
  (2217, '监听器修改', 2011, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:listener:edit', '#', 'admin', NOW(3), ''),
  (2218, '监听器删除', 2011, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:listener:remove', '#', 'admin', NOW(3), ''),
  (2219, '监听器导出', 2011, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:listener:export', '#', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 仅向超级管理员授权，并核对菜单编号、父菜单和权限标识
INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id
FROM sys_menu
WHERE (menu_id, parent_id, perms) IN (
  (2010, 2000, 'system:expression:list'),
  (2011, 2000, 'system:listener:list'),
  (2210, 2010, 'system:expression:query'),
  (2211, 2010, 'system:expression:add'),
  (2212, 2010, 'system:expression:edit'),
  (2213, 2010, 'system:expression:remove'),
  (2214, 2010, 'system:expression:export'),
  (2215, 2011, 'system:listener:query'),
  (2216, 2011, 'system:listener:add'),
  (2217, 2011, 'system:listener:edit'),
  (2218, 2011, 'system:listener:remove'),
  (2219, 2011, 'system:listener:export')
);
