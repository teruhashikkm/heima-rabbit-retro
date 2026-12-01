
<script setup lang="ts">
import {ref} from 'vue'
import { RouterLink } from 'vue-router';

</script>

<template>
<div class="cart">
    <RouterLink to="/" class="curr">
        <i class="iconfont icon-cart"></i>
        <em>1</em>
    </RouterLink>
</div>
</template>

<style scoped lang="scss">
.curr {
    display: flex;
    position: relative;
    height: 32px;
    line-height: 32px;

    .icon-cart {
      font-size: 22px;
    }
    em {
        font-style: normal;
        position: absolute;
        right: 0;
        top: 0;
        transform: translate(50%, -50%);
        padding: 1px 6px;
        line-height: 1;
        background: $helpColor;
        color: #fff;
        font-size: 12px;
        border-radius: 10px;
        font-family: Arial;
    }
}
</style>