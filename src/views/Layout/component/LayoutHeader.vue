
<script setup lang="ts">
import LayoutHeaderUl from './LayoutHeaderUl.vue'
import HeaderCart from './HeaderCart.vue'

</script>

<template>
<div class="app-header">
    <div class="container">
        <div class="left-area">
            <h1 class="logo">
                <RouterLink to="/">小兔鲜</RouterLink>
            </h1>
            <LayoutHeaderUl />
        </div>
        <div class="right-area">
            <div class="search">
                <i class="iconfont icon-search"></i>
                <el-input type="text" placeholder="搜一搜" />
            </div>
            <HeaderCart />
        </div>
    </div>
</div>
</template>

<style scoped lang="scss">
.app-header {
  background: #fff;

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
        gap: 10px;
        .search {
            display: flex;
            border-bottom: #000 solid 1px;
            gap: 5px;
            align-items: center;
            .icon-search {
                font-size: 18px;
                margin-left: 5px;
            }
        }
    }

  }

}
</style>