
<script setup lang="ts">

import { ref } from 'vue';

const props = defineProps<{
    title: string,
    subTitle: string
}>();


</script>

<template>
<div class="home-panel">
    <div class="container">
        <div class="head">
            <h3>
                <span class="title">{{ props.title }}</span>
                <small>{{ props.subTitle }}</small>
            </h3>
        </div>
        <slot />
    </div>
</div>
</template>

<style scoped lang="scss">
.home-panel {
  background-color: #fff;

  .head {
    padding: 40px 0;
    display: flex;
    align-items: flex-end;
    padding: 6px;

    h3 {
        display: flex;
        align-items: baseline;
        padding: 6px;
        gap: 20px;
        .title {
            font-size: 32px;
            font-weight: normal;
            height: 35px;
            line-height: 35px;
        }
        small {
            font-size: 16px;
            font-weight: normal;
            color: #999;
        }
    }
  }
}
</style>