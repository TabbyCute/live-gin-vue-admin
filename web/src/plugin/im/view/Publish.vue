<template>
  <div class="gva-table-box">
    <el-form ref="formRef" :model="form" label-width="110px" class="im-notice">
      <el-form-item label="发送范围"
        ><el-radio-group v-model="mode">
          <el-radio-button v-if="auth.publish" value="publish"
            >指定用户</el-radio-button
          >
          <el-radio-button v-if="auth.broadcast" value="broadcast"
            >全体用户</el-radio-button
          >
        </el-radio-group></el-form-item
      >
      <template v-if="mode">
        <el-form-item
          v-for="f in fields"
          :key="f"
          :label="f === 'sendID' ? '通知账号' : labels[f]"
          :prop="f"
          :rules="[
            { required: required[mode].includes(f), message: '此项必填' }
          ]"
        >
          <field-input
            v-model="form[f]"
            :field="f"
            menu="imPublish"
            :auth="auth"
            searchable
            @media="(info) => (media = { ...info, url: form.attachment })"
            @busy="uploading = $event"
          />
        </el-form-item>
        <el-form-item
          ><el-button
            :type="mode === 'broadcast' ? 'danger' : 'primary'"
            :loading="saving"
            :disabled="uploading"
            @click="send"
            >{{
              mode === 'broadcast' ? '发送给全体用户' : '发送通知'
            }}</el-button
          ></el-form-item
        >
      </template>
      <el-alert
        v-else
        type="info"
        title="当前角色缺少通知发送权限"
        :closable="false"
      />
    </el-form>
  </div>
</template>
<script setup>
  import { computed, ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { useBtnAuth } from '@/utils/btnAuth'
  import { call } from '../api'
  import { labels, required } from '../config/fields'
  import FieldInput from '../components/FieldInput.vue'
  const auth = useBtnAuth(),
    mode = ref(auth.publish ? 'publish' : auth.broadcast ? 'broadcast' : '')
  const form = ref({ recvIDs: [] }),
    media = ref(null),
    formRef = ref(),
    saving = ref(false),
    uploading = ref(false)
  const fields = computed(() => [
    'sendID',
    ...(mode.value === 'publish' ? ['recvIDs'] : []),
    'text',
    'attachment',
    'externalUrl'
  ])
  async function send() {
    if (saving.value || !(await formRef.value.validate().catch(() => false)))
      return
    const action = mode.value
    const confirmed = await ElMessageBox.confirm(
      action === 'broadcast'
        ? '确认向所有 IM 用户发送这条通知？'
        : '确认发送给所选的 ' + form.value.recvIDs.length + ' 位用户？',
      '发送通知',
      { type: 'warning' }
    )
      .then(() => true)
      .catch(() => false)
    if (!confirmed) return
    saving.value = true
    try {
      const values = Object.fromEntries(
        fields.value.filter((k) => form.value[k]).map((k) => [k, form.value[k]])
      )
      if (media.value && media.value.url === values.attachment) {
        const { url, ...extra } = media.value
        Object.assign(values, extra)
      }
      await call(action, values)
      form.value = { sendID: values.sendID, recvIDs: [] }
      media.value = null
      ElMessage.success('通知已发送')
    } finally {
      saving.value = false
    }
  }
</script>
<style scoped>
  .im-notice {
    max-width: 720px;
  }
</style>
