export const labels = {
  ex: '扩展信息',
  keyword: '关键词',
  faceURL: '头像',
  headerImg: '头像',
  userID: '用户 ID',
  nickname: '昵称',
  nickName: '昵称',
  account: '账号',
  password: '密码',
  newPassword: '新密码',
  gender: '性别',
  birth: '生日',
  areaCode: '国际区号',
  phoneNumber: '手机号',
  phone: '手机号',
  email: '邮箱',
  status: '状态',
  platforms: '在线设备',
  platformID: '设备平台',
  reason: '原因',
  opUserID: '操作人',
  createTime: '创建时间',
  userIDs: '用户 ID',
  groupIDs: '群组 ID',
  groupID: '群组 ID',
  groupName: '群名称',
  memberCount: '成员数',
  ownerUserID: '群主 ID',
  memberUserIDs: '初始成员',
  adminUserIDs: '管理员',
  introduction: '群介绍',
  notification: '群公告',
  needVerification: '进群验证',
  lookMemberInfo: '查看成员资料',
  applyMemberFriend: '群内加好友',
  groupOwnerUserID: '群主 ID',
  groupOwnerUserName: '群主昵称',
  remark: '好友备注',
  friendUserID: '好友 ID',
  invitedUserIDs: '邀请用户',
  kickedUserIDs: '移除成员',
  mutedSeconds: '禁言时长（秒）',
  roleLevel: '成员角色',
  oldOwnerUserID: '原群主 ID',
  newOwnerUserID: '新群主 ID',
  joinTime: '入群时间',
  joinSource: '入群方式',
  muteEndTime: '禁言截止',
  sendID: '发送者 ID',
  recvID: '接收方 ID',
  recvIDs: '收件人',
  sendTime: '发送日期',
  contentType: '消息类型',
  sessionType: '会话类型',
  seq: '消息序号',
  conversationID: '会话 ID',
  senderNickname: '发送者昵称',
  content: '消息内容',
  isRevoked: '已撤回',
  logID: '日志 ID',
  logIDs: '日志 ID',
  systemType: '操作系统',
  platform: '客户端',
  version: '版本',
  filename: '文件名',
  startTime: '开始时间',
  endTime: '结束时间',
  text: '通知正文',
  externalUrl: '外部链接',
  attachment: '通知附件'
}
export const choices = {
  gender: [
    [0, '保密'],
    [1, '男'],
    [2, '女']
  ],
  roleLevel: [
    [20, '普通成员'],
    [60, '管理员']
  ],
  platformID: [
    [1, 'iOS'],
    [2, 'Android'],
    [3, 'Windows'],
    [4, 'macOS'],
    [5, 'Web'],
    [6, '小程序'],
    [7, 'Linux'],
    [8, 'Android 平板'],
    [9, 'iPad']
  ],
  sessionType: [
    [1, '单聊'],
    [4, '通知']
  ],
  needVerification: [
    [0, '邀请免验证'],
    [1, '全部验证'],
    [2, '无需验证']
  ],
  applyMemberFriend: [
    [0, '允许'],
    [1, '禁止']
  ],
  lookMemberInfo: [
    [0, '允许'],
    [1, '禁止']
  ],
  contentType: [
    [101, '文字'],
    [102, '图片'],
    [103, '语音'],
    [104, '视频'],
    [105, '文件'],
    [106, '@ 消息'],
    [107, '合并转发'],
    [108, '名片'],
    [109, '位置'],
    [110, '自定义'],
    [114, '引用'],
    [115, '表情'],
    [1400, '通知']
  ]
}
export const multiple = (key) => key.endsWith('IDs')
export const required = {
  createAccount: ['nickname', 'password'],
  editAccount: ['userID'],
  resetPassword: ['userID', 'newPassword'],
  block: ['userID', 'reason'],
  unblock: ['userIDs'],
  addDefaultsUsers: ['userIDs'],
  delDefaultsUsers: ['userIDs'],
  addDefaultsGroups: ['groupIDs'],
  delDefaultsGroups: ['groupIDs'],
  logout: ['userID', 'platformID'],
  deleteFriend: ['ownerUserID', 'friendUserID'],
  createGroup: ['groupName', 'ownerUserID'],
  editGroup: ['groupID', 'groupName'],
  invite: ['groupID', 'invitedUserIDs'],
  kick: ['groupID', 'kickedUserIDs'],
  muteMember: ['groupID', 'userID', 'mutedSeconds'],
  setMember: ['groupID', 'userID', 'roleLevel'],
  transfer: ['groupID', 'oldOwnerUserID', 'newOwnerUserID'],
  addSender: ['nickName'],
  editSender: ['userID', 'nickName'],
  publish: ['sendID', 'recvIDs', 'text'],
  broadcast: ['sendID', 'text']
}
export function safeUrl(value) {
  try {
    const u = new URL(value)
    return ['http:', 'https:'].includes(u.protocol) &&
      !u.username &&
      !u.password
      ? u.href
      : ''
  } catch {
    return ''
  }
}
export function display(key, value, menu) {
  if (value == null || value === '' || (value === 0 && key.endsWith('Time')))
    return '—'
  if (key.endsWith('Time') && Number(value))
    return new Date(
      Number(value) * (Number(value) < 1e11 ? 1000 : 1)
    ).toLocaleString('zh-CN', { hour12: false })
  if (key === 'status')
    return (
      (menu === 'imGroups'
        ? { 0: '正常', 1: '封禁', 2: '已解散', 3: '全员禁言' }
        : { 0: '离线', 1: '在线', 2: '离线' })[value] ?? value
    )
  if (key === 'roleLevel' && Number(value) === 100) return '群主'
  if (key === 'joinSource')
    return { 2: '邀请', 3: '搜索', 4: '二维码' }[value] ?? value
  if (key === 'platforms')
    return (value || []).map((v) => display('platformID', v)).join('、') || '—'
  if (key === 'isRevoked') return value ? '是' : '否'
  return choices[key]?.find(([n]) => n === Number(value))?.[1] ?? value
}
