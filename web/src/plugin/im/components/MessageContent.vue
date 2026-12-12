<template>
  <el-image
    v-if="image"
    :src="image"
    :preview-src-list="[image]"
    preview-teleported
    fit="cover"
    style="width: 48px; height: 48px"
  />
  <audio v-else-if="audio" :src="audio" controls preload="none" />
  <video v-else-if="video" :src="video" controls preload="none" width="160" />
  <a v-else-if="file" :href="file" target="_blank" rel="noopener noreferrer">{{
    body.fileName || '查看文件'
  }}</a>
  <span v-else>{{ summary }}</span>
</template>
<script setup>
  import { computed } from 'vue'
  import { safeUrl } from '../config/fields'
  const props = defineProps({ row: Object })
  function parse(value) {
    if (typeof value !== 'string') return value || {}
    try {
      return JSON.parse(value)
    } catch {
      return { text: value }
    }
  }
  const body = computed(() => parse(props.row.content))
  const image = computed(() =>
    safeUrl(body.value?.sourcePicture?.url || body.value?.bigPicture?.url)
  )
  const video = computed(() => safeUrl(body.value?.videoUrl))
  const audio = computed(
    () =>
      Number(props.row.contentType) === 103 && safeUrl(body.value?.sourceUrl)
  )
  const file = computed(
    () =>
      Number(props.row.contentType) === 105 && safeUrl(body.value?.sourceUrl)
  )
  const summary = computed(
    () =>
      body.value?.content ||
      body.value?.text ||
      body.value?.nickname ||
      body.value?.description ||
      body.value?.detail ||
      props.row.content ||
      '—'
  )
</script>
