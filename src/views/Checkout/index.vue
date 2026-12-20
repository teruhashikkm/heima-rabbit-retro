<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getPreOrder, submitOrder } from '@/api/order'
import { useCartStore } from '@/stores/cartStore'
import type { ApiResult } from '@/types/schema'
import Address from './components/Address.vue'

type PreOrder = ApiResult<'/member/order/pre', 'get'>
type PreOrderAddress = NonNullable<PreOrder['userAddresses']>[number]

const router = useRouter()
const cartStore = useCartStore()

// 结算信息
const preOrder = ref<PreOrder>({})
const addressList = computed(() => preOrder.value.userAddresses ?? [])
const curAddress = ref<PreOrderAddress | null>(null)

async function loadPreOrder() {
  try {
    const res = await getPreOrder()
    preOrder.value = res ?? {}
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '获取结算信息失败')
  }
}
onMounted(loadPreOrder)

// 配送时间与支付方式
const deliveryTimes = [
  { value: 1, label: '不限送货时间：周一至周日' },
  { value: 2, label: '工作日送货：周一至周五' },
  { value: 3, label: '双休日、假日送货：周六至周日' },
]
const deliveryTimeType = ref(1)

const payTypes = [
  { value: 1, label: '在线支付' },
  { value: 2, label: '货到付款' },
]
const payType = ref(1)

// 提交订单
const submitting = ref(false)

async function handleSubmit() {
  if (!curAddress.value?.id) {
    ElMessage.warning('请先选择收货地址')
    return
  }
  submitting.value = true
  try {
    const res = await submitOrder({
      deliveryTimeType: deliveryTimeType.value,
      payType: payType.value,
      payChannel: 1,
      buyerMessage: '',
      goods: (preOrder.value.goods ?? []).map(item => ({
        skuId: item.skuId ?? '',
        count: item.count ?? 0,
      })),
      addressId: curAddress.value.id,
    })
    if (!res?.id) {
      ElMessage.error('提交订单失败')
      return
    }
    // 下单后服务端会移除已下单的商品，刷新购物车
    await cartStore.updateNewList()
    await router.push({ path: '/pay', query: { id: res.id } })
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '提交订单失败')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="xtx-pay-checkout-page">
    <div class="container">
      <div class="wrapper">
        <!-- 收货地址 -->
        <Address v-model="curAddress" :address-list="addressList" />
        <!-- 商品信息 -->
        <h3 class="box-title">商品信息</h3>
        <div class="box-body">
          <el-table :data="preOrder.goods ?? []" row-key="id" border class="goods-table">
            <el-table-column label="商品信息" min-width="520">
              <template #default="{ row }">
                <div class="info">
                  <img :src="row.picture" alt="" />
                  <div class="right">
                    <p>{{ row.name }}</p>
                    <p>{{ row.attrsText }}</p>
                  </div>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="单价" width="170" align="center">
              <template #default="{ row }">&yen;{{ row.price }}</template>
            </el-table-column>
            <el-table-column label="数量" width="170" align="center">
              <template #default="{ row }">{{ row.count }}</template>
            </el-table-column>
            <el-table-column label="小计" width="170" align="center">
              <template #default="{ row }">&yen;{{ row.totalPrice }}</template>
            </el-table-column>
            <el-table-column label="实付" width="170" align="center">
              <template #default="{ row }">&yen;{{ row.totalPayPrice }}</template>
            </el-table-column>
          </el-table>
        </div>
        <!-- 配送时间 -->
        <h3 class="box-title">配送时间</h3>
        <div class="box-body">
          <el-button
            v-for="item in deliveryTimes"
            :key="item.value"
            class="my-btn"
            :class="{ active: deliveryTimeType === item.value }"
            @click="deliveryTimeType = item.value"
          >{{ item.label }}</el-button>
        </div>
        <!-- 支付方式 -->
        <h3 class="box-title">支付方式</h3>
        <div class="box-body">
          <el-button
            v-for="item in payTypes"
            :key="item.value"
            class="my-btn"
            :class="{ active: payType === item.value }"
            @click="payType = item.value"
          >{{ item.label }}</el-button>
          <span class="pay-tip">货到付款需付5元手续费</span>
        </div>
        <!-- 金额明细 -->
        <h3 class="box-title">金额明细</h3>
        <div class="box-body">
          <div class="total">
            <dl>
              <dt>商品件数：</dt>
              <dd>{{ preOrder.summary?.goodsCount ?? 0 }}件</dd>
            </dl>
            <dl>
              <dt>商品总价：</dt>
              <dd>¥{{ (preOrder.summary?.totalPrice ?? 0).toFixed(2) }}</dd>
            </dl>
            <dl>
              <dt>运<i />费：</dt>
              <dd>¥{{ (preOrder.summary?.postFee ?? 0).toFixed(2) }}</dd>
            </dl>
            <dl>
              <dt>应付总额：</dt>
              <dd class="price">{{ (preOrder.summary?.totalPayPrice ?? 0).toFixed(2) }}</dd>
            </dl>
          </div>
        </div>
        <!-- 提交订单 -->
        <div class="submit">
          <el-button
            type="primary"
            size="large"
            :loading="submitting"
            :disabled="!curAddress"
            @click="handleSubmit"
          >提交订单</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.xtx-pay-checkout-page {
  margin-top: 20px;

  .wrapper {
    background: #fff;
    padding: 0 20px;

    .box-title {
      font-size: 16px;
      font-weight: normal;
      padding-left: 10px;
      line-height: 70px;
      border-bottom: 1px solid #f5f5f5;
    }

    .box-body {
      padding: 20px 0;
    }
  }
}

.goods-table {
  :deep(th.el-table__cell) {
    background: #f5f5f5;
    font-weight: normal;
  }

  .info {
    display: flex;
    text-align: left;

    img {
      width: 70px;
      height: 70px;
      margin-right: 20px;
    }

    .right {
      line-height: 24px;

      p:last-child {
        color: #999;
      }
    }
  }
}

.my-btn {
  width: 228px;
  height: 50px;
  margin-left: 0;
  margin-right: 25px;
  color: #666666;
  border-color: #e4e4e4;

  &.active,
  &:hover {
    border-color: $xtxColor;
  }
}

.pay-tip {
  color: #999;
}

.total {
  dl {
    display: flex;
    justify-content: flex-end;
    line-height: 50px;

    dt {
      i {
        display: inline-block;
        width: 2em;
      }
    }

    dd {
      width: 240px;
      text-align: right;
      padding-right: 70px;

      &.price {
        font-size: 20px;
        color: $priceColor;
      }
    }
  }
}

.submit {
  text-align: right;
  padding: 60px;
  border-top: 1px solid #f5f5f5;
}
</style>
