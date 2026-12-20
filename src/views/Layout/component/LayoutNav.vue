
<script setup lang="ts">
import { RouterLink, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/userStore'

const userStore = useUserStore()
const router = useRouter()

// 退出登录：清用户信息并回登录页
function logout() {
  userStore.clearUserInfo()
  router.push('/login')
}
</script>

<template>
<nav class="app-topnav">
    <div class="container">
        <ul>
            <!-- 按登录状态区分展示 -->
            <template v-if="userStore.isLogin">
                <li>
                    <RouterLink to="/">
                        <i class="iconfont icon-user"></i>
                        {{ userStore.userInfo.account }}
                    </RouterLink>
                </li>
                <li>
                    <el-popconfirm
                        title="确认退出吗?"
                        confirm-button-text="确认"
                        cancel-button-text="取消"
                        @confirm="logout"
                    >
                        <template #reference>
                            <el-button link class="nav-link">退出登录</el-button>
                        </template>
                    </el-popconfirm>
                </li>
                <li>
                    <RouterLink to="/member/order">我的订单</RouterLink>
                </li>
                <li>
                    <RouterLink to="/member">会员中心</RouterLink>
                </li>
            </template>
            <template v-else>
                <li>
                    <el-button link class="nav-link" @click="router.push('/login')">请先登录</el-button>
                </li>
                <li>
                    <RouterLink to="/">帮助中心</RouterLink>
                </li>
                <li>
                    <RouterLink to="/">关于我们</RouterLink>
                </li>
            </template>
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
                i {
                    font-size: 14px;
                    margin-right: 2px;
                }
                &:hover {
                    color: $xtxColor;
                }
            }

            .nav-link {
                height: auto;
                padding: 0;
                font-size: inherit;
                font-weight: normal;
                vertical-align: baseline;
                --el-button-text-color: #cdcdcd;
                --el-button-hover-link-text-color: #{$xtxColor};
                --el-button-active-color: #{$xtxColor};
            }
        }
    }
}
</style>
