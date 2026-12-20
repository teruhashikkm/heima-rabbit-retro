<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useCartStore, type CartItem } from '@/stores/cartStore'

const router = useRouter()
const cartStore = useCartStore()

function singleCheck(item: CartItem, selected: boolean | string | number) {
  cartStore.singleCheck(item.skuId, Boolean(selected))
}

function allCheck(selected: boolean | string | number) {
  cartStore.allCheck(Boolean(selected))
}

function delCart(item: CartItem) {
  cartStore.delCart(item.skuId)
}

function changeCount(item: CartItem, count: number | undefined) {
  if (count == null) return
  cartStore.changeCount(item.skuId, count)
}
</script>

<template>
  <div class="xtx-cart-page">
    <div class="container">
      <div class="cart">
        <el-table :data="cartStore.cartList" row-key="skuId" style="width: 100%">
          <el-table-column width="120">
            <template #header>
              <el-checkbox :model-value="cartStore.isAll" @change="allCheck" />
            </template>
            <template #default="{ row }">
              <!-- 单选框 -->
              <el-checkbox
                :model-value="row.selected"
                @change="singleCheck(row, $event)"
              />
            </template>
          </el-table-column>
          <el-table-column label="商品信息" min-width="400">
            <template #default="{ row }">
              <div class="goods">
                <RouterLink :to="`/detail/${row.id}`">
                  <img :src="row.picture" alt="" />
                </RouterLink>
                <div>
                  <p class="name ellipsis">
                    {{ row.name }}
                  </p>
                  <p class="attr ellipsis">{{ row.attrsText }}</p>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="单价" width="220" align="center">
            <template #default="{ row }">
              <p>&yen;{{ row.price }}</p>
            </template>
          </el-table-column>
          <el-table-column label="数量" width="180" align="center">
            <template #default="{ row }">
              <el-input-number
                :model-value="row.count"
                :min="1"
                @change="changeCount(row, $event)"
              />
            </template>
          </el-table-column>
          <el-table-column label="小计" width="180" align="center">
            <template #default="{ row }">
              <p class="f16 red">&yen;{{ (row.price * row.count).toFixed(2) }}</p>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="140" align="center">
            <template #default="{ row }">
              <p>
                <el-popconfirm
                  title="确认删除吗?"
                  confirm-button-text="确认"
                  cancel-button-text="取消"
                  @confirm="delCart(row)"
                >
                  <template #reference>
                    <el-button link class="delete-btn">删除</el-button>
                  </template>
                </el-popconfirm>
              </p>
            </template>
          </el-table-column>
          <template #empty>
            <div class="cart-none">
              <el-empty description="购物车列表为空">
                <el-button type="primary">随便逛逛</el-button>
              </el-empty>
            </div>
          </template>
        </el-table>
      </div>
      <!-- 操作栏 -->
      <div class="action">
        <div class="batch">
          共 {{ cartStore.allCount }} 件商品，已选择 {{ cartStore.selectedCount }} 件，商品合计：
          <span class="red">¥ {{ cartStore.selectedPrice.toFixed(2) }} </span>
        </div>
        <div class="total">
          <el-button
            size="large"
            type="primary"
            :disabled="cartStore.selectedCount === 0"
            @click="router.push('/checkout')"
          >下单结算</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.xtx-cart-page {
  .container {
    display:flex;
    flex-direction: column;
    gap: 20px;
  

    .cart {
      background: #fff;
      color: #666;
    }

    .delete-btn {
      height: auto;
      padding: 0;
      font-size: inherit;
      font-weight: normal;
      vertical-align: baseline;
      --el-button-text-color: #333;
      --el-button-hover-link-text-color: #333;
    }

    .cart-none {
      text-align: center;
      padding: 120px 0;
      background: #fff;

      p {
        color: #999;
        padding: 20px 0;
      }
    }

    .red {
      color: $priceColor;
    }

    .green {
      color: $xtxColor;
    }

    .f16 {
      font-size: 16px;
    }

    .goods {
      display: flex;
      align-items: center;

      img {
        width: 100px;
        height: 100px;
      }

      >div {
        width: 280px;
        font-size: 16px;
        padding-left: 10px;

        .name {
          margin-bottom: 4px;
        }

        .attr {
          font-size: 14px;
          color: #999;
        }
      }
    }

    .action {
      display: flex;
      background: #fff;
      height: 80px;
      align-items: center;
      font-size: 16px;
      justify-content: space-between;
      padding: 0 30px;

      .xtx-checkbox {
        color: #999;
      }

      .batch {
        a {
          margin-left: 20px;
        }
      }

      .red {
        font-size: 18px;
        margin-right: 20px;
        font-weight: bold;
      }
    }

    .tit {
      color: #666;
      font-size: 16px;
      font-weight: normal;
      line-height: 50px;
    }
  }
}
</style>
