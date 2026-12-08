
<script setup lang="ts">
import LayoutHeaderUl from './LayoutHeaderUl.vue'
import { useScroll } from '@vueuse/core'
const { y } = useScroll(window)

</script>

<template>
<div class="app-header" :class="{ show: y > 78 }">
    <div class="container">
        <div class="left-area">
            <h1 class="logo">
                <RouterLink to="/">小兔鲜</RouterLink>
            </h1>
            <LayoutHeaderUl />
        </div>
        <div class="right-area">
            <RouterLink to="/">品牌</RouterLink>
            <RouterLink to="/">专题</RouterLink>
        </div>
    </div>
</div>
</template>

<style scoped lang="scss">
.app-header {
    background: #fff;
    transform: translateY(-100%);
    opacity: 0;
    position: fixed;
    width: 100%;
    z-index: 100;
    &.show {
        transition: all 0.3s linear;
        transform: none;
        opacity: 1;
    }
  .container {
    display: flex;
    align-items: center;
    justify-content: space-between;
    

    .left-area {
        display: flex;
        gap: 10px;
        align-items: center;
        .logo {
            width: 200px;

            a {
                display: block;
                height: 132px;
                width: 100%;
                text-indent: -9999px;
                background: url('@/assets/images/logo.png') no-repeat center 18px / contain;
            }
        }

    }
    .right-area {
        display: flex;
        padding: 0px 50px;
        gap: 50px;
        border-left: 2px solid $xtxColor;
    }

  }
}
</style>