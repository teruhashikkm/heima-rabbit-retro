<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getRelevant } from '@/api/detail'
import { useUserStore } from '@/stores/userStore'
import GoodsItem from '@/component/GoodsItem.vue'
import type { ApiResult } from '@/types/schema'

const userStore = useUserStore()

// 猜你喜欢
const likeList = ref<ApiResult<'/goods/relevant', 'get'>>([])

async function loadLikeList() {
  try {
    likeList.value = (await getRelevant({ limit: 4 })) ?? []
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '获取推荐商品失败')
  }
}
onMounted(loadLikeList)
</script>

<template>
  <div class="home-overview">
    <!-- 用户信息 -->
    <div class="user-meta">
      <div class="avatar">
        <img :src="userStore.userInfo.avatar" alt="" />
      </div>
      <h4>{{ userStore.userInfo.account }}</h4>
    </div>
    <div class="item">
      <el-button link class="entry">
        <span class="iconfont icon-hy"></span>
        <p>会员中心</p>
      </el-button>
      <el-button link class="entry">
        <span class="iconfont icon-aq"></span>
        <p>安全设置</p>
      </el-button>
      <el-button link class="entry">
        <span class="iconfont icon-dw"></span>
        <p>地址管理</p>
      </el-button>
    </div>
  </div>
  <div class="like-container">
    <div class="home-panel">
      <div class="header">
        <h4>猜你喜欢</h4>
      </div>
      <div class="goods-list">
        <GoodsItem v-for="good in likeList" :key="good.id" :goods="good" />
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.home-overview {
  height: 132px;
  background: url(@/assets/images/center-bg.png) no-repeat center / cover;
  display: flex;

  .user-meta {
    flex: 1;
    display: flex;
    align-items: center;

    .avatar {
      width: 85px;
      height: 85px;
      border-radius: 50%;
      overflow: hidden;
      margin-left: 60px;

      img {
        width: 100%;
        height: 100%;
      }
    }

    h4 {
      padding-left: 26px;
      font-size: 18px;
      font-weight: normal;
      color: white;
    }
  }

  .item {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: space-around;

    .entry {
      height: auto;
      padding: 0;
      margin-left: 0;
      display: flex;
      flex-direction: column;
      color: white;
      font-size: 16px;
      --el-button-text-color: #fff;
      --el-button-hover-link-text-color: #fff;
      --el-button-active-color: #fff;

      .iconfont {
        font-size: 32px;
      }

      p {
        line-height: 32px;
      }
    }
  }
}

.like-container {
  margin-top: 20px;
  border-radius: 4px;
  background-color: #fff;
}

.home-panel {
  background-color: #fff;
  padding: 0 20px;

  .header {
    height: 66px;
    border-bottom: 1px solid #f5f5f5;
    padding: 18px 0;
    display: flex;
    justify-content: space-between;
    align-items: baseline;

    h4 {
      font-size: 22px;
      font-weight: 400;
    }
  }

  .goods-list {
    display: flex;
    justify-content: space-around;
  }
}
</style>
