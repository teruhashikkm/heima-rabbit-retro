
<script setup lang="ts">
import LayoutNav from './component/LayoutNav.vue'
import LayoutHeader from './component/LayoutHeader.vue'
import LayoutFooter from './component/LayoutFooter.vue'
</script>
<template>
<div class="layout">
    <LayoutNav />
    <LayoutHeader />
    <RouterView />
    <LayoutFooter />
</div>
</template>
<style scoped lang="scss">

</style>