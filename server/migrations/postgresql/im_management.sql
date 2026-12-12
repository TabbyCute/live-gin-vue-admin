-- Install the optional IM module in an existing GVA database.
BEGIN;
SELECT pg_advisory_xact_lock(hashtext('gva.im.authorization'));
DO $menus$
DECLARE item record; parent bigint; menu bigint;
BEGIN
  FOR item IN SELECT * FROM (VALUES
    ('im', 'IM管理', '', 'chat-dot-round', '', 'view/routerHolder.vue', 1),
    ('imMonitor', '数据监控', 'im', '', '', 'plugin/im/view/index.vue', 2),
    ('imChat', '业务系统', 'im', '', '', 'view/routerHolder.vue', 3),
    ('imChatUser', '用户管理', 'imChat', '', '', 'view/routerHolder.vue', 4),
    ('imAccounts', '用户列表', 'imChatUser', '', '', 'plugin/im/view/index.vue', 5),
    ('imBlocked', '封禁列表', 'imChatUser', '', '', 'plugin/im/view/index.vue', 6),
    ('imRegistration', '注册管理', 'imChat', '', '', 'view/routerHolder.vue', 7),
    ('imDefaultUsers', '默认好友', 'imRegistration', '', '', 'plugin/im/view/index.vue', 8),
    ('imDefaultGroups', '默认群组', 'imRegistration', '', '', 'plugin/im/view/index.vue', 9),
    ('imSystem', 'IM系统', 'im', '', '', 'view/routerHolder.vue', 10),
    ('imUser', '用户管理', 'imSystem', '', '', 'view/routerHolder.vue', 11),
    ('imUsers', '用户列表', 'imUser', '', '', 'plugin/im/view/index.vue', 12),
    ('imFriends', '关系链', 'imUser', '', 'imUsers', 'plugin/im/view/index.vue', 13),
    ('imGroupsRoot', '群组管理', 'imSystem', '', '', 'view/routerHolder.vue', 14),
    ('imGroups', '群组列表', 'imGroupsRoot', '', '', 'plugin/im/view/index.vue', 15),
    ('imMembers', '群成员', 'imGroupsRoot', '', 'imGroups', 'plugin/im/view/index.vue', 16),
    ('imMessage', '消息管理', 'imSystem', '', '', 'view/routerHolder.vue', 17),
    ('imDirect', '用户消息', 'imMessage', '', '', 'plugin/im/view/index.vue', 18),
    ('imGroupMessages', '群组消息', 'imMessage', '', '', 'plugin/im/view/index.vue', 19),
    ('imLogRoot', '日志管理', 'imSystem', '', '', 'view/routerHolder.vue', 20),
    ('imLogs', '日志列表', 'imLogRoot', '', '', 'plugin/im/view/index.vue', 21),
    ('imNotices', '通知管理', 'imSystem', '', '', 'view/routerHolder.vue', 22),
    ('imSenders', '通知账号', 'imNotices', '', '', 'plugin/im/view/index.vue', 23),
    ('imPublish', '发送通知', 'imNotices', '', '', 'plugin/im/view/index.vue', 24),
    ('imSettings', '账号设置', 'im', '', '', 'view/routerHolder.vue', 25),
    ('imProfile', '个人信息', 'imSettings', '', '', 'plugin/im/view/index.vue', 26),
    ('imPassword', '修改密码', 'imSettings', '', '', 'plugin/im/view/index.vue', 27)
  ) AS entries(name,title,parent_name,icon,active,component,position) ORDER BY position LOOP
    parent := 0;
    IF item.parent_name <> '' THEN
      SELECT id INTO STRICT parent FROM sys_base_menus WHERE name=item.parent_name AND deleted_at IS NULL;
    END IF;
    SELECT id INTO menu FROM sys_base_menus WHERE name=item.name AND deleted_at IS NULL;
    IF menu IS NULL THEN
      INSERT INTO sys_base_menus(created_at,updated_at,parent_id,path,name,hidden,component,sort,active_name,keep_alive,default_menu,title,icon,close_tab,menu_level)
      VALUES(now(),now(),parent,item.name,item.name,item.active<>'',item.component,item.position,item.active,false,false,item.title,item.icon,false,0)
      RETURNING id INTO menu;
    END IF;
    INSERT INTO sys_authority_menus(sys_base_menu_id,sys_authority_authority_id)
      SELECT menu,888 WHERE EXISTS(SELECT 1 FROM sys_authorities WHERE authority_id=888)
      ON CONFLICT DO NOTHING;
  END LOOP;
END $menus$;
DO $actions$
DECLARE item record; menu bigint; button bigint; endpoint text;
BEGIN
  FOR item IN SELECT * FROM (VALUES
    ('imMonitor', 'metrics', '查看监控'),
    ('imAccounts', 'accounts', '查询聊天用户'),
    ('imAccounts', 'createAccount', '创建用户'),
    ('imAccounts', 'editAccount', '编辑用户'),
    ('imAccounts', 'resetPassword', '重置密码'),
    ('imAccounts', 'block', '封禁'),
    ('imBlocked', 'blocked', '查询封禁'),
    ('imBlocked', 'unblock', '解封'),
    ('imDefaultUsers', 'defaultsUsers', '查询默认好友'),
    ('imDefaultUsers', 'addDefaultsUsers', '添加默认好友'),
    ('imDefaultUsers', 'delDefaultsUsers', '移除默认好友'),
    ('imDefaultGroups', 'defaultsGroups', '查询默认群组'),
    ('imDefaultGroups', 'addDefaultsGroups', '添加默认群组'),
    ('imDefaultGroups', 'delDefaultsGroups', '移除默认群组'),
    ('imUsers', 'users', '查询IM用户'),
    ('imUsers', 'logout', '强制下线'),
    ('imFriends', 'friends', '查看关系链'),
    ('imFriends', 'deleteFriend', '删除好友关系'),
    ('imGroups', 'groups', '查询群组'),
    ('imGroups', 'createGroup', '创建群'),
    ('imGroups', 'editGroup', '编辑群资料'),
    ('imGroups', 'muteGroup', '全员禁言'),
    ('imGroups', 'unmuteGroup', '解除全员禁言'),
    ('imGroups', 'dismiss', '解散群'),
    ('imMembers', 'members', '查询群成员'),
    ('imMembers', 'invite', '邀请成员'),
    ('imMembers', 'kick', '移除成员'),
    ('imMembers', 'muteMember', '禁言成员'),
    ('imMembers', 'unmuteMember', '解除成员禁言'),
    ('imMembers', 'setMember', '设置群成员'),
    ('imMembers', 'transfer', '转让群主'),
    ('imDirect', 'directMessages', '查询用户消息'),
    ('imDirect', 'revokeDirect', '撤回用户消息'),
    ('imGroupMessages', 'groupMessages', '查询群组消息'),
    ('imGroupMessages', 'revokeGroup', '撤回群组消息'),
    ('imLogs', 'logs', '查询日志'),
    ('imLogs', 'downloadLog', '下载日志'),
    ('imLogs', 'deleteLog', '删除日志'),
    ('imSenders', 'senders', '查询通知账号'),
    ('imSenders', 'addSender', '创建通知账号'),
    ('imSenders', 'editSender', '编辑通知账号'),
    ('imPublish', 'publish', '向指定用户发送通知'),
    ('imPublish', 'broadcast', '向全体用户发送通知'),
    ('imProfile', 'self', '查询个人资料'),
    ('imProfile', 'updateSelf', '修改个人资料'),
    ('imPassword', 'changePassword', '修改本人密码'),
    ('imAccounts', 'imAccountsUpload', '上传文件'),
    ('imAccounts', 'imAccountsComplete', '确认上传'),
    ('imGroups', 'imGroupsUpload', '上传文件'),
    ('imGroups', 'imGroupsComplete', '确认上传'),
    ('imSenders', 'imSendersUpload', '上传文件'),
    ('imSenders', 'imSendersComplete', '确认上传'),
    ('imPublish', 'imPublishUpload', '上传文件'),
    ('imPublish', 'imPublishComplete', '确认上传'),
    ('imProfile', 'imProfileUpload', '上传文件'),
    ('imProfile', 'imProfileComplete', '确认上传')
  ) AS entries(menu_name,action,title) LOOP
    SELECT id INTO STRICT menu FROM sys_base_menus WHERE name=item.menu_name AND deleted_at IS NULL;
    endpoint := '/im/' || item.action;
    INSERT INTO sys_apis(created_at,updated_at,path,description,api_group,method)
      SELECT now(),now(),endpoint,item.title,'IM管理','POST' WHERE NOT EXISTS
      (SELECT 1 FROM sys_apis WHERE path=endpoint AND method='POST' AND deleted_at IS NULL);
    SELECT id INTO button FROM sys_base_menu_btns WHERE sys_base_menu_id=menu AND name=item.action AND deleted_at IS NULL;
    IF button IS NULL THEN
      INSERT INTO sys_base_menu_btns(created_at,updated_at,sys_base_menu_id,name,"desc")
      VALUES(now(),now(),menu,item.action,item.title) RETURNING id INTO button;
    END IF;
    IF EXISTS(SELECT 1 FROM sys_authorities WHERE authority_id=888) THEN
      INSERT INTO sys_authority_btns(authority_id,sys_menu_id,sys_base_menu_btn_id)
        SELECT 888,menu,button WHERE NOT EXISTS
        (SELECT 1 FROM sys_authority_btns WHERE authority_id=888 AND sys_menu_id=menu AND sys_base_menu_btn_id=button);
      INSERT INTO casbin_rule(ptype,v0,v1,v2) SELECT 'p','888',endpoint,'POST'
        WHERE NOT EXISTS(SELECT 1 FROM casbin_rule WHERE ptype='p' AND v0='888' AND v1=endpoint AND v2='POST');
    END IF;
  END LOOP;
END $actions$;
INSERT INTO sys_apis(created_at,updated_at,path,description,api_group,method)
SELECT now(),now(),'/im/dashboard/*','查看服务监控','IM管理',verb FROM (VALUES ('GET'),('POST')) AS methods(verb)
WHERE NOT EXISTS(SELECT 1 FROM sys_apis WHERE path='/im/dashboard/*' AND method=verb AND deleted_at IS NULL);
INSERT INTO casbin_rule(ptype,v0,v1,v2)
SELECT 'p','888','/im/dashboard/*',verb FROM (VALUES ('GET'),('POST')) AS methods(verb)
WHERE EXISTS(SELECT 1 FROM sys_authorities WHERE authority_id=888)
AND NOT EXISTS(SELECT 1 FROM casbin_rule WHERE ptype='p' AND v0='888' AND v1='/im/dashboard/*' AND v2=verb);
COMMIT;
