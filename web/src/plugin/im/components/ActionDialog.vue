<template>
  <el-dialog
    v-model="open"
    :title="action?.title"
    width="min(560px,94vw)"
    destroy-on-close
    :close-on-click-modal="false"
    @closed="reset"
  >
    <el-form v-if="action" ref="formRef" :model="form" label-width="120px">
      <el-form-item
        v-for="field in action.fields"
        :key="field"
        :prop="field"
        :label="label(field)"
        :rules="rules(field)"
      >
        <span v-if="locked.includes(field)">{{
          Array.isArray(form[field]) ? form[field].join('、') : form[field]
        }}</span>
        <el-input
          v-else-if="id === 'addSender' && field === 'userID'"
          v-model.trim="form[field]"
          placeholder="留空自动分配，或输入未使用的 ID"
          clearable
        />
        <field-input
          v-else
          v-model="form[field]"
          :field="field"
          :menu="menu"
          :auth="auth"
          searchable
          @media="setMedia"
          @busy="uploading = $event"
        />
      </el-form-item>
    </el-form>
    <template #footer
      ><el-button @click="open = false">取消</el-button
      ><el-button
        :type="danger ? 'danger' : 'primary'"
        :loading="saving"
        :disabled="uploading"
        @click="submit"
        >{{ action?.title }}</el-button
      ></template
    >
  </el-dialog>
</template>
<script setup>
  import { computed, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import FieldInput from './FieldInput.vue'
  import { actions } from '../config/catalog'
  import { labels, required, multiple } from '../config/fields'
  import { call } from '../api'
  const props = defineProps({ menu: String, auth: Object })
  const emit = defineEmits(['done'])
  const id = ref(''),
    form = ref({}),
    locked = ref([]),
    formRef = ref(),
    open = ref(false),
    saving = ref(false),
    uploading = ref(false),
    media = ref(null)
  const action = computed(() => actions[id.value])
  const danger = computed(() =>
    /^(delete|delDefaults|dismiss|kick|block$|logout|revoke|transfer|broadcast)/.test(
      id.value
    )
  )
  function label(field) {
    if (id.value === 'addSender' && field === 'userID') return '通知账号 ID'
    return field === 'ownerUserID' && id.value === 'deleteFriend'
      ? '所属用户 ID'
      : labels[field] || field
  }
  function rules(f) {
    return (required[id.value] || []).includes(f)
      ? [{ required: true, message: '请填写' + label(f) }]
      : []
  }
  function show(operation, initial = {}, immutable = []) {
    if (!props.auth[operation]) return
    id.value = operation
    locked.value = immutable
    form.value = Object.fromEntries(
      actions[operation].fields.map((k) => [
        k,
        initial[k] ?? (multiple(k) ? [] : undefined)
      ])
    )
    media.value = null
    open.value = true
  }
  function setMedia(info) {
    media.value = { ...info, url: form.value.attachment }
  }
  function reset() {
    form.value = {}
    id.value = ''
    media.value = null
  }
  async function submit() {
    if (saving.value || !(await formRef.value.validate().catch(() => false)))
      return
    saving.value = true
    try {
      const values = Object.fromEntries(
        Object.entries(form.value).filter(
          ([, val]) =>
            val != null && val !== '' && (!Array.isArray(val) || val.length)
        )
      )
      if (media.value && media.value.url === values.attachment) {
        const { url, ...extra } = media.value
        Object.assign(values, extra)
      }
      await call(id.value, values)
      ElMessage.success(action.value.title + '成功')
      open.value = false
      emit('done')
    } finally {
      saving.value = false
    }
  }
  defineExpose({ show })
</script>
