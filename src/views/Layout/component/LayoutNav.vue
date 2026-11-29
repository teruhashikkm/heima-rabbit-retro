
<script setup lang="ts">
import {ref} from 'vue'
import { RouterLink } from 'vue-router';

</script>

<template>
<nav class="app-topnav">
    <div class="container">
        <ul>
            <li>
                <RouterLink to="/">
                    <i class=" iconfont icon-user""></i>
                    13788886666
                </RouterLink>
            </li>
            <li>
                <RouterLink to="/">退出登录</RouterLink>
            </li>
            <li>
                <RouterLink to="/">我的订单</RouterLink>
            </li>
            <li>
                <RouterLink to="/">会员中心</RouterLink>
            </li>
        </ul>
    </div>
</nav>
</template>

<style scoped lang="scss">
.app-topnav {
    background: #333;
    ul {
        display: flex;
        width: 100%;
        justify-content: flex-end;
        align-items: center;
        height: 53px;
        li{
            &:not(:first-child)::before {
                margin: 0px 10px;
                content:'';
                display: inline-block;
                height: 12px;
                border-left: 1px solid #666;
            }
            a {
                color: #cdcdcd;
                &:hover {
                    color: $xtxColor;
                }
            }
        }
    }
}
</style>