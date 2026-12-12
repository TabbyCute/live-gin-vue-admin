<template>
  <div v-if="spec">
    <div v-if="detail" class="gva-search-box">
      <el-page-header @back="back" :content="detailTitle" />
    </div>
    <el-alert
      v-if="!auth[spec.query]"
      type="info"
      title="当前角色缺少查询权限"
      :closable="false"
    />
    <div v-if="auth[spec.query] && filters.length" class="gva-search-box">
      <el-form inline @submit.prevent="search">
        <el-form-item
          v-for="f in filters"
          :key="f"
          :label="
            f === 'recvID' && menu === 'imGroupMessages' ? '群组 ID' : labels[f]
          "
        >
          <field-input
            v-model="draft[f]"
            :field="f"
            :auth="auth"
            :menu="menu"
          />
        </el-form-item>
        <el-form-item
          ><el-button type="primary" native-type="submit">查询</el-button
          ><el-button @click="clear">重置</el-button></el-form-item
        >
      </el-form>
    </div>
    <div class="gva-table-box">
      <div v-if="toolbar.length" class="gva-btn-list">
        <el-button
          v-for="id in toolbar"
          :key="id"
          type="primary"
          @click="act(id)"
          >{{ actions[id].title }}</el-button
        >
      </div>
      <template v-if="auth[spec.query]">
        <el-alert
          v-if="error"
          :title="error"
          type="error"
          show-icon
          :closable="false"
        />
        <el-table v-loading="loading" :data="rows" stripe>
          <el-table-column
            v-for="f in spec.columns"
            :key="f"
            :label="labels[f]"
            :min-width="width(f)"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <el-avatar
                v-if="f === 'faceURL'"
                :src="safeUrl(row.faceURL)"
                :size="34"
                >{{
                  (row.nickname || row.nickName || row.groupName || '·').slice(
                    0,
                    1
                  )
                }}</el-avatar
              >
              <message-content v-else-if="f === 'content'" :row="row" />
              <span v-else>{{ display(f, row[f], menu) }}</span>
            </template>
          </el-table-column>
          <el-table-column
            v-if="rowActions.length || nextPage"
            label="操作"
            fixed="right"
            min-width="160"
          >
            <template #default="{ row }">
              <el-button
                v-if="nextPage"
                link
                type="primary"
                @click="details(row)"
                >{{ menu === 'imUsers' ? '关系链' : '群成员' }}</el-button
              >
              <el-button
                v-for="id in rowActions.filter((id) => applicable(id, row))"
                :key="id"
                link
                type="primary"
                @click="act(id, row)"
                >{{ actions[id].title }}</el-button
              >
            </template>
          </el-table-column>
        </el-table>
        <div class="gva-pagination">
          <el-pagination
            v-model:current-page="page"
            v-model:page-size="size"
            :page-sizes="[10, 20, 50, 100]"
            :total="total"
            layout="total, sizes, prev, pager, next"
            @size-change="onSize"
            @current-change="load"
          />
        </div>
      </template>
    </div>
    <action-dialog ref="dialog" :menu="menu" :auth="auth" @done="refresh" />
  </div>
</template>
<script setup>
  import { ref, onMounted } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useBtnAuth } from '@/utils/btnAuth'
  import { actions, pages } from '../config/catalog'
  import { labels, display, safeUrl } from '../config/fields'
  import { call } from '../api'
  import FieldInput from '../components/FieldInput.vue'
  import ActionDialog from '../components/ActionDialog.vue'
  import MessageContent from '../components/MessageContent.vue'
  const route = useRoute(),
    router = useRouter(),
    auth = useBtnAuth()
  const menu = route.name,
    spec = pages[menu],
    detail = ['imFriends', 'imMembers'].includes(menu)
  const parentID = String(
    (menu === 'imFriends' ? route.query.userID : route.query.groupID) || ''
  )
  const detailTitle =
    (menu === 'imFriends' ? '关系链 · ' : '群成员 · ') + parentID
  const filters = detail ? [] : actions[spec.query].fields
  const toolbar = spec.toolbar.filter((id) => auth[id]),
    rowActions = spec.row.filter((id) => auth[id])
  const candidate =
    menu === 'imUsers' ? 'imFriends' : menu === 'imGroups' ? 'imMembers' : ''
  const nextPage =
    candidate &&
    router
      .getRoutes()
      .some(
        (r) => r.name === candidate && r.meta.btns?.[pages[candidate].query]
      )
  const draft = ref({}),
    query = ref({}),
    rows = ref([]),
    total = ref(0),
    page = ref(1),
    size = ref(20),
    dialog = ref(),
    loading = ref(false),
    error = ref('')
  let version = 0
  async function load() {
    if (!auth[spec.query]) return
    if (detail && !parentID) {
      error.value = '请从列表选择要查看的用户或群组'
      return
    }
    const ticket = ++version
    loading.value = true
    try {
      const values = detail
        ? { [menu === 'imFriends' ? 'userID' : 'groupID']: parentID }
        : query.value
      const data = await call(spec.query, values, {
        page: page.value,
        pageSize: size.value
      })
      if (ticket !== version) return
      rows.value = data.list
      total.value = data.total
      error.value = ''
    } catch (e) {
      if (ticket === version) {
        error.value = e.message
        rows.value = []
        total.value = 0
      }
    } finally {
      if (ticket === version) loading.value = false
    }
  }
  function search() {
    query.value = Object.fromEntries(
      Object.entries(draft.value).filter(([, v]) => v !== '' && v != null)
    )
    page.value = 1
    load()
  }
  function clear() {
    draft.value = {}
    search()
  }
  function onSize() {
    page.value = 1
    load()
  }
  function refresh() {
    if (rows.value.length === 1 && page.value > 1) page.value--
    load()
  }
  function width(f) {
    return f === 'faceURL'
      ? 64
      : f === 'content'
        ? 240
        : f.endsWith('Time')
          ? 165
          : f.endsWith('ID')
            ? 145
            : 105
  }
  function back() {
    router.push({ name: menu === 'imFriends' ? 'imUsers' : 'imGroups' })
  }
  function details(row) {
    router.push({
      name: candidate,
      query:
        menu === 'imUsers'
          ? { userID: row.userID }
          : {
              groupID: row.groupID,
              owner: row.groupOwnerUserID || row.ownerUserID
            }
    })
  }
  function applicable(id, r) {
    if (id.startsWith('revoke')) return !r.isRevoked
    if (id === 'muteGroup') return Number(r.status) !== 3
    if (id === 'unmuteGroup') return Number(r.status) === 3
    if (id === 'downloadLog') return !!r.downloadTicket
    if (
      ['kick', 'setMember', 'transfer', 'muteMember'].includes(id) &&
      Number(r.roleLevel) === 100
    )
      return false
    if (id === 'unmuteMember') return Number(r.muteEndTime) > Date.now()
    return true
  }
  async function act(id, row = {}) {
    if (id === 'downloadLog') {
      const data = await call(id, { logID: row.downloadTicket })
      const link = safeUrl(data.url)
      if (link) {
        const a = document.createElement('a')
        a.href = link
        a.target = '_blank'
        a.rel = 'noopener noreferrer'
        a.click()
      }
      return
    }
    const v = { ...row }
    if (menu === 'imMembers')
      Object.assign(v, {
        groupID: parentID,
        oldOwnerUserID: route.query.owner,
        newOwnerUserID: row.userID,
        kickedUserIDs: row.userID ? [row.userID] : []
      })
    if (id === 'deleteFriend')
      Object.assign(v, { ownerUserID: parentID, friendUserID: row.userID })
    if (id === 'unblock' || id === 'delDefaultsUsers') v.userIDs = [row.userID]
    if (id === 'delDefaultsGroups') v.groupIDs = [row.groupID]
    if (id === 'deleteLog') v.logIDs = [row.logID]
    if (id.startsWith('revoke')) v.userID = row.sendID
    if (id === 'logout') v.platformID = row.platforms?.[0]
    if (id === 'muteMember') v.mutedSeconds = 600
    const fixed = actions[id].fields.filter(
      (f) =>
        v[f] != null &&
        (f.endsWith('ID') || f.endsWith('IDs') || f === 'seq') &&
        f !== 'platformID'
    )
    dialog.value.show(id, v, fixed)
  }
  onMounted(load)
</script>
