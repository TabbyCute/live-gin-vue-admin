// These operation identifiers match the server catalog and GVA button grants.
export const actions = {
  metrics: { title: '查看监控', fields: [] },
  accounts: { title: '查询聊天用户', fields: ['keyword'] },
  createAccount: {
    title: '创建用户',
    fields: [
      'account',
      'phoneNumber',
      'areaCode',
      'email',
      'nickname',
      'password',
      'faceURL',
      'gender',
      'birth'
    ]
  },
  editAccount: {
    title: '编辑用户',
    fields: [
      'userID',
      'nickname',
      'faceURL',
      'gender',
      'birth',
      'phoneNumber',
      'areaCode'
    ]
  },
  resetPassword: { title: '重置密码', fields: ['userID', 'newPassword'] },
  block: { title: '封禁', fields: ['userID', 'reason'] },
  blocked: { title: '查询封禁', fields: ['keyword'] },
  unblock: { title: '解封', fields: ['userIDs'] },
  defaultsUsers: { title: '查询默认好友', fields: ['keyword'] },
  addDefaultsUsers: { title: '添加默认好友', fields: ['userIDs'] },
  delDefaultsUsers: { title: '移除默认好友', fields: ['userIDs'] },
  defaultsGroups: { title: '查询默认群组', fields: ['keyword'] },
  addDefaultsGroups: { title: '添加默认群组', fields: ['groupIDs'] },
  delDefaultsGroups: { title: '移除默认群组', fields: ['groupIDs'] },
  users: { title: '查询IM用户', fields: ['userID', 'nickName'] },
  logout: { title: '强制下线', fields: ['userID', 'platformID'] },
  friends: { title: '查看关系链', fields: ['userID'] },
  deleteFriend: {
    title: '删除好友关系',
    fields: ['ownerUserID', 'friendUserID']
  },
  groups: { title: '查询群组', fields: ['groupID', 'groupName'] },
  createGroup: {
    title: '创建群',
    fields: [
      'groupName',
      'ownerUserID',
      'memberUserIDs',
      'adminUserIDs',
      'faceURL',
      'introduction',
      'notification',
      'needVerification',
      'lookMemberInfo',
      'applyMemberFriend'
    ]
  },
  editGroup: {
    title: '编辑群资料',
    fields: [
      'groupID',
      'groupName',
      'faceURL',
      'introduction',
      'notification',
      'needVerification',
      'lookMemberInfo',
      'applyMemberFriend'
    ]
  },
  muteGroup: { title: '全员禁言', fields: ['groupID'] },
  unmuteGroup: { title: '解除全员禁言', fields: ['groupID'] },
  dismiss: { title: '解散群', fields: ['groupID'] },
  members: { title: '查询群成员', fields: ['groupID'] },
  invite: {
    title: '邀请成员',
    fields: ['groupID', 'invitedUserIDs', 'reason']
  },
  kick: { title: '移除成员', fields: ['groupID', 'kickedUserIDs', 'reason'] },
  muteMember: {
    title: '禁言成员',
    fields: ['groupID', 'userID', 'mutedSeconds']
  },
  unmuteMember: { title: '解除成员禁言', fields: ['groupID', 'userID'] },
  setMember: {
    title: '设置群成员',
    fields: ['groupID', 'userID', 'roleLevel', 'nickname']
  },
  transfer: {
    title: '转让群主',
    fields: ['groupID', 'oldOwnerUserID', 'newOwnerUserID']
  },
  directMessages: {
    title: '查询用户消息',
    fields: ['sendID', 'recvID', 'sendTime', 'contentType', 'sessionType']
  },
  revokeDirect: {
    title: '撤回用户消息',
    fields: ['userID', 'conversationID', 'seq']
  },
  groupMessages: {
    title: '查询群组消息',
    fields: ['recvID', 'sendTime', 'contentType']
  },
  revokeGroup: {
    title: '撤回群组消息',
    fields: ['userID', 'conversationID', 'seq']
  },
  logs: { title: '查询日志', fields: ['keyword', 'startTime', 'endTime'] },
  downloadLog: { title: '下载日志', fields: ['logID'] },
  deleteLog: { title: '删除日志', fields: ['logIDs'] },
  senders: { title: '查询通知账号', fields: ['keyword'] },
  addSender: {
    title: '创建通知账号',
    fields: ['userID', 'nickName', 'faceURL']
  },
  editSender: {
    title: '编辑通知账号',
    fields: ['userID', 'nickName', 'faceURL']
  },
  publish: {
    title: '向指定用户发送通知',
    fields: ['sendID', 'recvIDs', 'text', 'externalUrl', 'attachment']
  },
  broadcast: {
    title: '向全体用户发送通知',
    fields: ['sendID', 'text', 'externalUrl', 'attachment']
  },
  self: { title: '查询个人资料', fields: [] },
  updateSelf: { title: '修改个人资料', fields: [] },
  changePassword: { title: '修改本人密码', fields: [] }
}

export const pages = {
  imAccounts: {
    query: 'accounts',
    columns:
      'faceURL userID nickname account gender phoneNumber email status'.split(
        ' '
      ),
    toolbar: ['createAccount'],
    row: ['editAccount', 'resetPassword', 'block']
  },
  imBlocked: {
    query: 'blocked',
    columns:
      'faceURL userID nickname phoneNumber reason opUserID createTime'.split(
        ' '
      ),
    toolbar: [],
    row: ['unblock']
  },
  imDefaultUsers: {
    query: 'defaultsUsers',
    columns: 'faceURL userID nickname createTime'.split(' '),
    toolbar: ['addDefaultsUsers'],
    row: ['delDefaultsUsers']
  },
  imDefaultGroups: {
    query: 'defaultsGroups',
    columns: 'faceURL groupID groupName memberCount'.split(' '),
    toolbar: ['addDefaultsGroups'],
    row: ['delDefaultsGroups']
  },
  imUsers: {
    query: 'users',
    columns: 'faceURL userID nickname status platforms createTime'.split(' '),
    toolbar: [],
    row: ['logout']
  },
  imFriends: {
    query: 'friends',
    columns: 'faceURL userID nickname remark createTime'.split(' '),
    toolbar: [],
    row: ['deleteFriend']
  },
  imGroups: {
    query: 'groups',
    columns:
      'faceURL groupID groupName memberCount groupOwnerUserID groupOwnerUserName status createTime'.split(
        ' '
      ),
    toolbar: ['createGroup'],
    row: ['editGroup', 'muteGroup', 'unmuteGroup', 'dismiss']
  },
  imMembers: {
    query: 'members',
    columns:
      'faceURL userID nickname roleLevel joinTime joinSource muteEndTime'.split(
        ' '
      ),
    toolbar: ['invite'],
    row: ['kick', 'muteMember', 'unmuteMember', 'setMember', 'transfer']
  },
  imDirect: {
    query: 'directMessages',
    columns:
      'senderNickname sendID recvID content contentType sessionType sendTime isRevoked'.split(
        ' '
      ),
    toolbar: [],
    row: ['revokeDirect']
  },
  imGroupMessages: {
    query: 'groupMessages',
    columns:
      'groupName groupID senderNickname sendID content contentType sendTime isRevoked'.split(
        ' '
      ),
    toolbar: [],
    row: ['revokeGroup']
  },
  imLogs: {
    query: 'logs',
    columns:
      'userID nickname systemType platform version filename ex createTime'.split(
        ' '
      ),
    toolbar: [],
    row: ['downloadLog', 'deleteLog']
  },
  imSenders: {
    query: 'senders',
    columns: 'faceURL userID nickName createTime'.split(' '),
    toolbar: ['addSender'],
    row: ['editSender']
  }
}
