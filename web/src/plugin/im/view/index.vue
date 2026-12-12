<template>
  <component :is="component" :key="route.fullPath" />
</template>
<script setup>
  import { computed } from 'vue'
  import { useRoute } from 'vue-router'
  import ResourceList from './ResourceList.vue'
  import Monitor from './Monitor.vue'
  import Profile from './Profile.vue'
  import Publish from './Publish.vue'
  defineOptions({ name: 'ImManagement' })
  const route = useRoute()
  const component = computed(
    () =>
      ({
        imMonitor: Monitor,
        imProfile: Profile,
        imPassword: Profile,
        imPublish: Publish
      })[route.name] || ResourceList
  )
</script>
