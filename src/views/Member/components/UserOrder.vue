<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getOrderList } from '@/api/order'
import type { ApiResult } from '@/types/schema'

type OrderPage = ApiResult<'/member/order', 'get'>
type Order = NonNullable<OrderPage['items']>[number]

const router = useRouter()

// tab 列表
const tabTypes = [
  { name: 'all', label: '全部订单' },
  { name: 'unpay', label: '待付款' },
  { name: 'deliver', label: '待发货' },
  { name: 'receive', label: '待收货' },
  { name: 'comment', label: '待评价' },
  { name: 'complete', label: '已完成' },
  { name: 'cancel', label: '已取消' },
]

const activeTab = ref('all')
const query = reactive<{ orderState?: string; page: number; pageSize: number }>({
  page: 1,
  pageSize: 2,
})

// 订单列表
const orderList = ref<Order[]>([])
const total = ref(0)

async function loadOrders() {
  try {
    const res = await getOrderList(query)
    orderList.value = res?.items ?? []
    total.value = res?.counts ?? 0
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '获取订单失败')
  }
}
onMounted(loadOrders)

// tab 切换：回到第一页重新查
function tabChange(name: string | number) {
  query.orderState = name === 'all' ? undefined : String(name)
  query.page = 1
  loadOrders()
}

function pageChange(page: number) {
  query.page = page
  loadOrders()
}

const stateMap: Record<number, string> = {
  1: '待付款',
  2: '待发货',
  3: '待收货',
  4: '待评价',
  5: '已完成',
  6: '已取消',
}

function formatPayState(state?: number) {
  return state == null ? '' : stateMap[state] ?? ''
}

function formatCountdown(seconds?: number) {
  const total = Math.max(seconds ?? 0, 0)
  if (total === 0) return '已超时'
  const minutes = Math.floor(total / 60)
  const secs = total % 60
  return `${String(minutes).padStart(2, '0')}分${String(secs).padStart(2, '0')}秒`
}

function toPay(order: Order) {
  if (!order.id) return
  router.push({ path: '/pay', query: { id: order.id } })
}
</script>

<template>
  <div class="order-container">
    <el-tabs v-model="activeTab" @tab-change="tabChange">
      <!-- tab 切换 -->
      <el-tab-pane v-for="item in tabTypes" :key="item.name" :label="item.label" :name="item.name" />

      <div class="main-container">
        <div v-if="orderList.length === 0" class="holder-container">
          <el-empty description="暂无订单数据" />
        </div>
        <div v-else>
          <!-- 订单列表 -->
          <div v-for="order in orderList" :key="order.id" class="order-item">
            <div class="head">
              <span>下单时间：{{ order.createTime }}</span>
              <span>订单编号：{{ order.id }}</span>
              <!-- 未付款，倒计时时间还有 -->
              <span v-if="order.orderState === 1" class="down-time">
                <i class="iconfont icon-down-time"></i>
                <b>付款截止: {{ formatCountdown(order.countdown) }}</b>
              </span>
            </div>
            <div class="body">
              <div class="column goods">
                <ul>
                  <li v-for="item in order.skus ?? []" :key="item.id">
                    <RouterLink v-if="item.spuId" class="image" :to="`/detail/${item.spuId}`">
                      <img :src="item.image" alt="" />
                    </RouterLink>
                    <div v-else class="image">
                      <img :src="item.image" alt="" />
                    </div>
                    <div class="info">
                      <p class="name ellipsis-2">{{ item.name }}</p>
                      <p class="attr ellipsis">
                        <span>{{ item.attrsText }}</span>
                      </p>
                    </div>
                    <div class="price">¥{{ (item.realPay ?? 0).toFixed(2) }}</div>
                    <div class="count">x{{ item.quantity }}</div>
                  </li>
                </ul>
              </div>
              <div class="column state">
                <p>{{ formatPayState(order.orderState) }}</p>
                <p v-if="order.orderState === 3">
                  <el-button link class="green-link">查看物流</el-button>
                </p>
                <p v-if="order.orderState === 4">
                  <el-button link class="green-link">评价商品</el-button>
                </p>
                <p v-if="order.orderState === 5">
                  <el-button link class="green-link">查看评价</el-button>
                </p>
              </div>
              <div class="column amount">
                <p class="red">¥{{ (order.payMoney ?? 0).toFixed(2) }}</p>
                <p>（含运费：¥{{ (order.postFee ?? 0).toFixed(2) }}）</p>
                <p>{{ order.payType === 2 ? '货到付款' : '在线支付' }}</p>
              </div>
              <div class="column action">
                <el-button v-if="order.orderState === 1" type="primary" size="small" @click="toPay(order)">立即付款</el-button>
                <el-button v-if="order.orderState === 3" type="primary" size="small">确认收货</el-button>
                <p><el-button link class="link-btn">查看详情</el-button></p>
                <p v-if="[2, 3, 4, 5].includes(order.orderState ?? 0)">
                  <el-button link class="link-btn">再次购买</el-button>
                </p>
                <p v-if="[4, 5].includes(order.orderState ?? 0)">
                  <el-button link class="link-btn">申请售后</el-button>
                </p>
                <p v-if="order.orderState === 1"><el-button link class="link-btn">取消订单</el-button></p>
              </div>
            </div>
          </div>
          <!-- 分页 -->
          <div class="pagination-container">
            <el-pagination
              :total="total"
              :page-size="query.pageSize"
              :current-page="query.page"
              background
              layout="prev, pager, next"
              @current-change="pageChange"
            />
          </div>
        </div>
      </div>
    </el-tabs>
  </div>
</template>

<style scoped lang="scss">
.order-container {
  padding: 10px 20px;

  .pagination-container {
    display: flex;
    justify-content: center;
  }

  .main-container {
    min-height: 500px;

    .holder-container {
      min-height: 500px;
      display: flex;
      justify-content: center;
      align-items: center;
    }
  }
}

.order-item {
  margin-bottom: 20px;
  border: 1px solid #f5f5f5;

  .head {
    height: 50px;
    line-height: 50px;
    background: #f5f5f5;
    padding: 0 20px;
    overflow: hidden;

    span {
      margin-right: 20px;

      &.down-time {
        margin-right: 0;
        float: right;

        i {
          vertical-align: middle;
          margin-right: 3px;
        }

        b {
          vertical-align: middle;
          font-weight: normal;
        }
      }
    }
  }

  .body {
    display: flex;
    align-items: stretch;

    .column {
      border-left: 1px solid #f5f5f5;
      text-align: center;
      padding: 20px;

      >p {
        padding-top: 10px;
      }

      &:first-child {
        border-left: none;
      }

      &.goods {
        flex: 1;
        padding: 0;
        align-self: center;

        ul {
          li {
            border-bottom: 1px solid #f5f5f5;
            padding: 10px;
            display: flex;

            &:last-child {
              border-bottom: none;
            }

            .image {
              width: 70px;
              height: 70px;
              border: 1px solid #f5f5f5;

              img {
                width: 100%;
                height: 100%;
              }
            }

            .info {
              width: 220px;
              text-align: left;
              padding: 0 10px;

              p {
                margin-bottom: 5px;

                &.name {
                  height: 38px;
                }

                &.attr {
                  color: #999;
                  font-size: 12px;

                  span {
                    margin-right: 5px;
                  }
                }
              }
            }

            .price {
              width: 100px;
            }

            .count {
              width: 80px;
            }
          }
        }
      }

      &.state {
        width: 120px;
      }

      &.amount {
        width: 200px;

        .red {
          color: $priceColor;
        }
      }

      &.action {
        width: 140px;
      }
    }
  }
}

.link-btn,
.green-link {
  height: auto;
  padding: 0;
  font-size: inherit;
  font-weight: normal;
  vertical-align: baseline;
}

.link-btn {
  --el-button-text-color: #333;
  --el-button-hover-link-text-color: #{$xtxColor};
}

.green-link {
  --el-button-text-color: #{$xtxColor};
}
</style>
