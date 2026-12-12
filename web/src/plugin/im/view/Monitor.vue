<template>
  <div class="gva-table-box">
    <el-alert
      v-if="!auth.metrics"
      type="info"
      title="当前角色缺少监控权限"
      :closable="false"
    />
    <template v-else>
      <div class="toolbar">
        <h3>今日 IM 运行数据</h3>
        <el-button :loading="loading" @click="refresh">刷新</el-button>
      </div>
      <el-alert v-if="error" type="error" :title="error" :closable="false" />
      <div v-if="data" class="statistics">
        <el-statistic
          v-for="[name, value] in metrics"
          :key="name"
          :title="name"
          :value="Number(value || 0)"
        />
      </div>
      <template v-if="data?.dashboardURL"
        ><div class="toolbar">
          <h3>服务监控</h3>
          <el-button @click="frame?.requestFullscreen()">全屏</el-button>
        </div>
        <iframe
          ref="frame"
          title="OpenIM 服务监控"
          :src="data.dashboardURL"
          referrerpolicy="no-referrer"
          allowfullscreen
        />
      </template>
    </template>
  </div>
</template>
<script setup>
  import { computed, onMounted, ref } from 'vue'
  import { useBtnAuth } from '@/utils/btnAuth'
  import { call } from '../api'
  const auth = useBtnAuth(),
    data = ref(null),
    loading = ref(false),
    error = ref(''),
    frame = ref()
  const metrics = computed(() => {
    const d = data.value,
      u = d['user/register'],
      g = d['group/create']
    return [
      ['用户总数', u.total],
      [
        '新增用户',
        Object.values(u.count || {}).reduce((a, b) => a + Number(b), 0)
      ],
      ['活跃用户', d['user/active'].userCount],
      ['群组总数', g.total],
      ['活跃群组', d['group/active'].groupCount],
      ['群消息', d['group/active'].msgCount]
    ]
  })
  async function refresh() {
    loading.value = true
    try {
      data.value = await call('metrics')
      error.value = ''
    } catch (e) {
      error.value = e.message
    } finally {
      loading.value = false
    }
  }
  onMounted(() => {
    if (auth.metrics) refresh()
  })
</script>
<style scoped>
  .toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 16px;
  }
  .statistics {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(110px, 1fr));
    gap: 20px;
    margin: 20px 0 32px;
  }
  iframe {
    height: 72vh;
    width: 100%;
    border: 0;
    background: #fff;
  }
</style>
