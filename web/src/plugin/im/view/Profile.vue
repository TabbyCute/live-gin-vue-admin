<template>
  <div class="gva-table-box">
    <el-form ref="formRef" :model="form" label-width="110px" class="im-account">
      <el-alert
        v-if="!allowed"
        type="info"
        title="当前角色缺少此操作权限"
        :closable="false"
      />
      <template v-else>
        <el-form-item v-if="!change" label="账号">{{
          form.userName
        }}</el-form-item>
        <el-form-item
          v-for="f in fields"
          :key="f"
          :label="f === 'password' ? '当前密码' : labels[f]"
          :prop="f"
          :rules="[
            { required: change || f === 'nickName', message: '此项必填' }
          ]"
        >
          <field-input
            v-if="editable"
            v-model="form[f]"
            :field="f"
            :auth="auth"
            :menu="menu"
            @busy="uploading = $event"
          />
          <span v-else>{{ form[f] || '—' }}</span>
        </el-form-item>
        <el-form-item v-if="change" label="确认新密码"
          ><el-input v-model="repeat" type="password" show-password
        /></el-form-item>
        <el-form-item v-if="editable"
          ><el-button
            type="primary"
            :disabled="uploading || !ready"
            :loading="saving"
            @click="save"
            >保存</el-button
          ></el-form-item
        >
      </template>
    </el-form>
  </div>
</template>
<script setup>
  import { onMounted, ref } from 'vue'
  import { useRoute } from 'vue-router'
  import { ElMessage } from 'element-plus'
  import { useUserStore } from '@/pinia/modules/user'
  import { useBtnAuth } from '@/utils/btnAuth'
  import FieldInput from '../components/FieldInput.vue'
  import { labels } from '../config/fields'
  import { call } from '../api'
  const menu = useRoute().name,
    auth = useBtnAuth(),
    user = useUserStore(),
    change = menu === 'imPassword'
  const allowed = auth[change ? 'changePassword' : 'self'],
    editable = allowed && (change || auth.updateSelf)
  const fields = change
    ? ['password', 'newPassword']
    : ['headerImg', 'nickName', 'phone', 'email']
  const form = ref({}),
    repeat = ref(''),
    uploading = ref(false),
    saving = ref(false),
    formRef = ref(),
    ready = ref(change)
  async function save() {
    if (!(await formRef.value.validate().catch(() => false))) return
    if (change && form.value.newPassword !== repeat.value) {
      ElMessage.error('两次输入的新密码不同')
      return
    }
    saving.value = true
    try {
      const values = Object.fromEntries(
        fields.map((k) => [k, form.value[k] || ''])
      )
      if (!change) values.enable = form.value.enable
      await call(change ? 'changePassword' : 'updateSelf', values)
      if (change) {
        form.value = {}
        repeat.value = ''
      } else await user.GetUserInfo()
      ElMessage.success('已保存')
    } finally {
      saving.value = false
    }
  }
  onMounted(async () => {
    if (!change && allowed) {
      form.value = (await call('self')).userInfo
      ready.value = true
    }
  })
</script>
<style scoped>
  .im-account {
    max-width: 600px;
  }
</style>
