
<script setup lang="ts">
import LayoutNav from './component/LayoutNav.vue'
import LayoutHeader from './component/LayoutHeader.vue'
import LayoutFooter from './component/LayoutFooter.vue'
import LayoutFixed from './component/LayoutFixed.vue'
import { useCategoryStore } from '@/stores/categoryStore'
import {onMounted} from 'vue'
const categoryStore = useCategoryStore();

onMounted(() => categoryStore.getCategory())
</script>
<template>
<div class="layout">
    <LayoutFixed />
    <LayoutNav />
    <LayoutHeader />
    <RouterView />
    <LayoutFooter />
</div>
</template>
<style scoped lang="scss">
.layout {
    display: flex;
    flex-direction: column;
    gap:20px;
}
</style>