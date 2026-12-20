<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getOrderDetail } from '@/api/order'

const route = useRoute()
const router = useRouter()

const paySuccess = computed(() => route.query.payResult === 'true')

const orderInfo = ref<Awaited<ReturnType<typeof getOrderDetail>>>({})

async function loadOrder() {
  const orderId = route.query.orderId
  if (typeof orderId !== 'string' || orderId.length === 0) return
  try {
    const res = await getOrderDetail(orderId)
    orderInfo.value = res ?? {}
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '获取订单失败')
  }
}
onMounted(loadOrder)
</script>

<template>
  <div class="xtx-pay-page">
    <div class="container">
      <!-- 支付结果 -->
      <div class="pay-result">
        <span v-if="paySuccess" class="iconfont icon-queren2 green"></span>
        <span v-else class="iconfont icon-shanchu red"></span>
        <p class="tit">支付{{ paySuccess ? '成功' : '失败' }}</p>
        <p class="tip">我们将尽快为您发货，收货期间请保持手机畅通</p>
        <p>支付方式：<span>支付宝</span></p>
        <p>支付金额：<span>¥{{ (orderInfo.payMoney ?? 0).toFixed(2) }}</span></p>
        <div class="btn">
          <el-button type="primary" style="margin-right: 20px" @click="router.push('/member/order')">查看订单</el-button>
          <el-button @click="router.push('/')">进入首页</el-button>
        </div>
        <p class="alert">
          <span class="iconfont icon-tip"></span>
          温馨提示：小兔鲜儿不会以订单异常、系统升级为由要求您点击任何网址链接进行退款操作，保护资产、谨慎操作。
        </p>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.pay-result {
  padding: 100px 0;
  background: #fff;
  text-align: center;
  margin-top: 20px;

  >.iconfont {
    font-size: 100px;
  }

  .green {
    color: #1dc779;
  }

  .red {
    color: $priceColor;
  }

  .tit {
    font-size: 24px;
  }

  .tip {
    color: #999;
  }

  p {
    line-height: 40px;
    font-size: 16px;
  }

  .btn {
    margin-top: 50px;
  }

  .alert {
    font-size: 12px;
    color: #999;
    margin-top: 50px;
  }
}
</style>
