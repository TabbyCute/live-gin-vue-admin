<template>
  <el-select v-if="choices[field]" v-model="value" clearable filterable>
    <el-option
      v-for="[id, title] in choices[field]"
      :key="id"
      :value="id"
      :label="title"
    />
  </el-select>
  <el-date-picker
    v-else-if="field === 'sendTime'"
    v-model="value"
    type="date"
    value-format="YYYY-MM-DD"
  />
  <el-date-picker
    v-else-if="['startTime', 'endTime', 'birth'].includes(field)"
    v-model="date"
    :type="field === 'birth' ? 'date' : 'datetime'"
  />
  <el-input-number
    v-else-if="['seq', 'mutedSeconds'].includes(field)"
    v-model="value"
    :min="1"
    :precision="0"
  />
  <el-select
    v-else-if="lookup || multiple(field)"
    v-model="value"
    :multiple="multiple(field)"
    filterable
    allow-create
    default-first-option
    clearable
    :remote="!!lookup"
    :remote-method="search"
    @visible-change="openOptions"
    :placeholder="
      multiple(field) ? '搜索或输入 ID，按回车添加' : '搜索或输入 ID'
    "
  >
    <el-option
      v-for="o in options"
      :key="o.id"
      :label="o.label"
      :value="o.id"
    />
  </el-select>
  <div
    v-else-if="['faceURL', 'attachment', 'headerImg'].includes(field)"
    class="im-file"
  >
    <el-input
      v-model="value"
      :readonly="field === 'attachment'"
      :placeholder="field === 'attachment' ? '选择图片或视频' : 'https://'"
      clearable
    />
    <input
      v-if="auth[menu + 'Upload'] && auth[menu + 'Complete']"
      type="file"
      :accept="field === 'attachment' ? 'image/*,video/mp4' : 'image/*'"
      :disabled="uploading"
      @change="chooseFile"
    />
    <small v-if="uploading">正在上传…</small>
  </div>
  <el-input
    v-else
    v-model="value"
    :type="
      field.toLowerCase().includes('password')
        ? 'password'
        : ['text', 'reason', 'introduction', 'notification'].includes(field)
          ? 'textarea'
          : 'text'
    "
    :show-password="field.toLowerCase().includes('password')"
    :rows="3"
    clearable
  />
</template>

<script setup>
  import { computed, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { ElMessage } from 'element-plus'
  import { choices, multiple } from '../config/fields'
  import { call, upload } from '../api'
  import { describeMedia } from '../config/media'
  const props = defineProps({
    field: String,
    menu: String,
    auth: Object,
    searchable: Boolean
  })
  const emit = defineEmits(['media', 'busy'])
  const value = defineModel()
  const router = useRouter()
  const date = computed({
    get: () => (value.value ? new Date(Number(value.value)) : null),
    set: (d) => {
      value.value = d?.getTime()
    }
  })
  const options = ref([]),
    uploading = ref(false)
  const lookup = computed(() => {
    if (!props.searchable) return null
    const f = props.field
    const spec =
      f === 'sendID' && props.menu === 'imPublish'
        ? ['imSenders', 'senders', 'userID', 'nickName', 'keyword']
        : ['groupID', 'groupIDs'].includes(f)
          ? ['imGroups', 'groups', 'groupID', 'groupName', 'groupName']
          : f.endsWith('UserID') ||
              f.endsWith('UserIDs') ||
              ['userID', 'userIDs', 'recvIDs'].includes(f)
            ? ['imUsers', 'users', 'userID', 'nickname', 'nickName']
            : null
    if (
      !spec ||
      !router
        .getRoutes()
        .some((r) => r.name === spec[0] && r.meta.btns?.[spec[1]])
    )
      return null
    return spec
  })
  let revision = 0
  async function search(term = '') {
    if (!lookup.value) return
    const [, op, id, title, filter] = lookup.value,
      version = ++revision
    const data = await call(op, term ? { [filter]: term } : {}, {
      page: 1,
      pageSize: 50
    })
    if (version === revision)
      options.value = data.list.map((r) => ({
        id: r[id],
        label: [r[title], r[id]].filter(Boolean).join(' · ')
      }))
  }
  function openOptions(open) {
    if (open) search().catch(() => {})
  }
  async function chooseFile(event) {
    const input = event.target,
      file = input.files?.[0]
    if (!file) return
    uploading.value = true
    emit('busy', true)
    try {
      const media =
        props.field === 'attachment' ? await describeMedia(file) : null
      const url = await upload(props.menu, file)
      value.value = url
      if (media) {
        const { coverFile, ...info } = media
        if (coverFile) {
          info.attachmentSnapshot = await upload(props.menu, coverFile)
          info.attachmentSnapshotSize = coverFile.size
        }
        emit('media', info)
      }
    } catch (e) {
      ElMessage.error(e.message)
    } finally {
      uploading.value = false
      emit('busy', false)
      input.value = ''
    }
  }
</script>
<style scoped>
  .im-file {
    width: 100%;
    display: grid;
    gap: 8px;
  }
  .el-select {
    min-width: 160px;
  }
</style>
