-- Day 13.3 数据字典菜单初始化数据
-- 系统管理 / 字典管理页面 + 字典数据页面 + 按钮权限
-- 可重复执行且不会覆盖已有数据

INSERT INTO sys_menu (
  menu_id, menu_name, parent_id, order_num, path, component, query, route_name,
  is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, remark
)
VALUES
  (105, '字典管理', 1, 6, 'dict', 'system/dict/index', '', 'SystemDict', 1, 0, 'C', '0', '0', 'system:dict:list', 'dict', 'admin', NOW(3), '字典管理菜单'),
  (106, '字典数据', 1, 7, 'dict-data/:dictId', 'system/dict/data', '', 'DictData', 1, 0, 'C', '1', '0', 'system:dict:list', 'dict', 'admin', NOW(3), '字典数据菜单'),
  (1025, '字典查询', 105, 1, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dict:query', '#', 'admin', NOW(3), ''),
  (1026, '字典新增', 105, 2, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dict:add', '#', 'admin', NOW(3), ''),
  (1027, '字典修改', 105, 3, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dict:edit', '#', 'admin', NOW(3), ''),
  (1028, '字典删除', 105, 4, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dict:remove', '#', 'admin', NOW(3), ''),
  (1029, '字典导出', 105, 5, '', NULL, '', '', 1, 0, 'F', '0', '0', 'system:dict:export', '#', 'admin', NOW(3), '')
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 授权给超级管理员角色
INSERT IGNORE INTO sys_role_menu (role_id, menu_id)
SELECT 1, menu_id
FROM sys_menu
WHERE (menu_id, parent_id, perms) IN (
  (105, 1, 'system:dict:list'), (106, 1, 'system:dict:list'),
  (1025, 105, 'system:dict:query'), (1026, 105, 'system:dict:add'),
  (1027, 105, 'system:dict:edit'), (1028, 105, 'system:dict:remove'),
  (1029, 105, 'system:dict:export')
);
