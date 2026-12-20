<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getOrderDetail } from '@/api/order'

const route = useRoute()
const id = route.query.id
if (typeof id !== 'string' || id.length === 0) {
  throw new Error('订单 id 不合法')
}
const orderId: string = id

const payInfo = ref<Awaited<ReturnType<typeof getOrderDetail>>>({})

// 支付倒计时
const remain = ref(0)
let timer: number | undefined

function stopCountDown() {
  if (timer !== undefined) {
    clearInterval(timer)
    timer = undefined
  }
}

function startCountDown(seconds: number) {
  stopCountDown()
  remain.value = seconds
  if (seconds <= 0) return
  timer = window.setInterval(() => {
    remain.value--
    if (remain.value <= 0) stopCountDown()
  }, 1000)
}

const formatTime = computed(() => {
  const total = Math.max(remain.value, 0)
  const minutes = Math.floor(total / 60)
  const seconds = total % 60
  return `${String(minutes).padStart(2, '0')}分${String(seconds).padStart(2, '0')}秒`
})

onUnmounted(stopCountDown)

async function loadOrder() {
  try {
    const res = await getOrderDetail(orderId)
    payInfo.value = res ?? {}
    startCountDown(payInfo.value.countdown ?? 0)
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '获取订单失败')
  }
}
onMounted(loadOrder)

// 本地模拟收银台（服务端渲染），确认支付后 302 回 /paycallback 并带上 orderId、payResult
const backUrl = encodeURIComponent(`${location.origin}/paycallback`)
const payUrl = `/api/pay/aliPay?orderId=${encodeURIComponent(orderId)}&redirect=${backUrl}`
</script>

<template>
  <div class="xtx-pay-page">
    <div class="container">
      <!-- 付款信息 -->
      <div class="pay-info">
        <span class="icon iconfont icon-queren2"></span>
        <div class="tip">
          <p>订单提交成功！请尽快完成支付。</p>
          <p>支付还剩 <span>{{ formatTime }}</span>，超时后将取消订单</p>
        </div>
        <div class="amount">
          <span>应付总额：</span>
          <span>¥{{ (payInfo.payMoney ?? 0).toFixed(2) }}</span>
        </div>
      </div>
      <!-- 付款方式 -->
      <div class="pay-type">
        <p class="head">选择以下支付方式付款</p>
        <div class="item">
          <p>支付平台</p>
          <a class="btn alipay" :href="payUrl" aria-label="支付宝"></a>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.xtx-pay-page {
  margin-top: 20px;
}

.pay-info {
  background: #fff;
  display: flex;
  align-items: center;
  height: 240px;
  padding: 0 80px;

  .icon {
    font-size: 80px;
    color: #1dc779;
  }

  .tip {
    padding-left: 10px;
    flex: 1;

    p {
      &:first-child {
        font-size: 20px;
        margin-bottom: 5px;
      }

      &:last-child {
        color: #999;
        font-size: 16px;
      }
    }
  }

  .amount {
    span {
      &:first-child {
        font-size: 16px;
        color: #999;
      }

      &:last-child {
        color: $priceColor;
        font-size: 20px;
      }
    }
  }
}

.pay-type {
  margin-top: 20px;
  background-color: #fff;
  padding-bottom: 70px;

  p {
    line-height: 70px;
    height: 70px;
    padding-left: 30px;
    font-size: 16px;

    &.head {
      border-bottom: 1px solid #f5f5f5;
    }
  }

  .btn {
    width: 150px;
    height: 50px;
    border: 1px solid #e4e4e4;
    text-align: center;
    line-height: 48px;
    margin-left: 30px;
    color: #666666;
    display: inline-block;

    &.alipay {
      background: url(https://cdn.cnbj1.fds.api.mi-img.com/mi-mall/7b6b02396368c9314528c0bbd85a2e06.png) no-repeat center / contain;
    }

    &:hover {
      border-color: $xtxColor;
    }
  }
}
</style>
