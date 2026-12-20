
<script setup lang="ts">
import { getDetail } from '@/api/detail';
import ImageView from '@/component/ImageView.vue'
import GoodsSku from './components/GoodsSku.vue'
import {computed, onMounted, ref} from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useCartStore } from '@/stores/cartStore'
import type { ApiResult } from '@/types/schema'

type Sku = NonNullable<ApiResult<'/goods', 'get'>['skus']>[number]

const cartStore = useCartStore()
const goods = ref<Awaited<ReturnType<typeof getDetail>>>({})
const route = useRoute()
const id = route.params.id;
if(typeof id !== 'string' || id.length === 0) {
    throw new Error('id 不合法');
}
async function getGoods() {
    const id = route.params.id;
    if(typeof id !== 'string' || id.length === 0) {
        throw new Error('id 不合法');
    }
    const res = await getDetail({id})
    goods.value = res
}
onMounted(() => getGoods())

const breadcrumb = computed(() => {
  const { categories, name } = goods.value
  const leaf = categories?.[0]   // 二级分类
  const parent = categories?.[1] // 一级分类
  if (!leaf?.id || !parent?.id) return null
  return {
    leaf: { id: leaf.id, name: leaf.name ?? '' },
    parent: { id: parent.id, name: parent.name ?? '' },
    name: name ?? '',
  }
})

// 选中的 sku：未选满规格为 null
const selectedSku = ref<Sku | null>(null)
function onSkuChange(sku: Sku | null) {
  selectedSku.value = sku
}

// 未选规格时取有库存 sku 的最低价
const minPriceSku = computed(() => {
  let min: Sku | null = null
  for (const sku of goods.value.skus ?? []) {
    if (!sku.inventory) continue
    if (min == null || Number(sku.price) < Number(min.price)) min = sku
  }
  return min
})

// 价格跟随选中的 sku；未选时显示最低价
const displayPrice = computed(() => selectedSku.value?.price ?? minPriceSku.value?.price ?? goods.value.price)
const displayOldPrice = computed(() => selectedSku.value?.oldPrice ?? minPriceSku.value?.oldPrice ?? goods.value.oldPrice)

// 数量
const count = ref(1)

async function addCart() {
  const sku = selectedSku.value
  if (!sku?.id) {
    ElMessage.warning('请选择规格')
    return
  }
  await cartStore.addCart({
    id: goods.value.id ?? '',
    name: goods.value.name ?? '',
    picture: goods.value.mainPictures?.[0] ?? '',
    price: Number(sku.price ?? 0),
    count: count.value,
    skuId: sku.id,
    attrsText: (sku.specs ?? [])
      .map(spec => `${spec.name}：${spec.valueName}`)
      .join(' '),
    selected: true,
  })
}

</script>

<template>
  <div class="xtx-goods-page">
    <div class="container">
      <div class="bread-container" v-if="breadcrumb">
        <el-breadcrumb separator="/">
          <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
          <el-breadcrumb-item :to="{ path: `/category/${breadcrumb.parent.id}` }">
            {{ breadcrumb.parent.name }}
          </el-breadcrumb-item>
          <el-breadcrumb-item :to="{ path: `/category/sub/${breadcrumb.leaf.id}` }">
            {{ breadcrumb.leaf.name }}
          </el-breadcrumb-item>
          <el-breadcrumb-item>{{ breadcrumb.name }}</el-breadcrumb-item>
        </el-breadcrumb>
      </div>
      <!-- 商品信息 -->
      <div class="info-container">
        <div>
          <div class="goods-info">
            <div class="media">
              <!-- 图片预览区 -->
              <ImageView :image-list="goods.mainPictures ?? []" />
              <!-- 统计数量 -->
              <ul class="goods-sales">
                <li>
                  <p>销量人气</p>
                  <p>{{ goods.salesCount ?? 0 }}+</p>
                  <p><i class="iconfont icon-task-filling"></i>销量人气</p>
                </li>
                <li>
                  <p>商品评价</p>
                  <p>{{ goods.commentCount ?? 0 }}+</p>
                  <p><i class="iconfont icon-comment-filling"></i>查看评价</p>
                </li>
                <li>
                  <p>收藏人气</p>
                  <p>{{ goods.collectCount ?? 0 }}+</p>
                  <p><i class="iconfont icon-favorite-filling"></i>收藏商品</p>
                </li>
                <li>
                  <p>品牌信息</p>
                  <p>{{ goods.brand?.name }}</p>
                  <p><i class="iconfont icon-dynamic-filling"></i>品牌主页</p>
                </li>
              </ul>
            </div>
            <div class="spec">
              <!-- 商品信息区 -->
              <p class="g-name">{{ goods.name }}</p>
              <p class="g-desc">{{ goods.desc }}</p>
              <p class="g-price">
                <span>{{ displayPrice }}</span>
                <span>{{ displayOldPrice }}</span>
              </p>
              <div class="g-service">
                <dl>
                  <dt>促销</dt>
                  <dd>12月好物放送，App领券购买直降120元</dd>
                </dl>
                <dl>
                  <dt>服务</dt>
                  <dd>
                    <span>无忧退货</span>
                    <span>快速退款</span>
                    <span>免费包邮</span>
                    <el-button link class="service-link">了解详情</el-button>
                  </dd>
                </dl>
              </div>
              <!-- 规格选择 -->
              <GoodsSku :goods="goods" @change="onSkuChange" />
              <!-- 数量 -->
              <div class="number-box">
                <span class="label">数量</span>
                <el-input-number v-model="count" :min="1" />
              </div>
              <div class="cart-action">
                <el-button size="large" type="primary" class="btn" @click="addCart">加入购物车</el-button>
              </div>
            </div>
          </div>
          <div class="goods-footer">
            <div class="goods-article">
              <!-- 商品详情 -->
              <div class="goods-tabs">
                <nav>
                  <a>商品详情</a>
                </nav>
                <div class="goods-detail">
                  <!-- 属性 -->
                  <ul class="attrs">
                    <li v-for="item in goods.details?.properties ?? []" :key="item.value ?? item.name ?? ''">
                      <span class="dt">{{ item.name }}</span>
                      <span class="dd">{{ item.value }}</span>
                    </li>
                  </ul>
                  <!-- 图片 -->
                  <img v-for="img in goods.details?.pictures ?? []" :key="img" :src="img" alt="" />
                </div>
              </div>
            </div>
            <!-- 24热榜+专题推荐：DetailHot 待接 -->
            <div class="goods-aside"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.xtx-goods-page {
  .goods-info {
    min-height: 600px;
    background: #fff;
    display: flex;

    .media {
      width: 580px;
      height: 600px;
      padding: 30px 50px;
    }

    .spec {
      flex: 1;
      padding: 30px 30px 30px 0;
    }
  }

  .goods-footer {
    display: flex;
    margin-top: 20px;

    .goods-article {
      width: 940px;
      margin-right: 20px;
    }

    .goods-aside {
      width: 280px;
      min-height: 1000px;
    }
  }

  .goods-tabs {
    min-height: 600px;
    background: #fff;
  }

  .number-box {
    display: flex;
    align-items: center;

    .label {
      width: 60px;
      color: #999;
      padding-left: 10px;
    }
  }

  .g-name {
    font-size: 22px;
  }

  .g-desc {
    color: #999;
    margin-top: 10px;
  }

  .g-price {
    margin-top: 10px;

    span {
      &::before {
        content: "¥";
        font-size: 14px;
      }

      &:first-child {
        color: $priceColor;
        margin-right: 10px;
        font-size: 22px;
      }

      &:last-child {
        color: #999;
        text-decoration: line-through;
        font-size: 16px;
      }
    }
  }

  .g-service {
    background: #f5f5f5;
    width: 500px;
    padding: 20px 10px 0 10px;
    margin-top: 10px;

    dl {
      padding-bottom: 20px;
      display: flex;
      align-items: center;

      dt {
        width: 50px;
        color: #999;
      }

      dd {
        color: #666;

        &:last-child {
          span {
            margin-right: 10px;

            &::before {
              content: "•";
              color: $xtxColor;
              margin-right: 2px;
            }
          }

          .service-link {
            height: auto;
            padding: 0;
            font-size: inherit;
            font-weight: normal;
            vertical-align: baseline;
            --el-button-text-color: #{$xtxColor};
          }
        }
      }
    }
  }

  .goods-sales {
    display: flex;
    width: 400px;
    align-items: center;
    text-align: center;
    height: 140px;

    li {
      flex: 1;
      position: relative;

      ~li::after {
        position: absolute;
        top: 10px;
        left: 0;
        height: 60px;
        border-left: 1px solid #e4e4e4;
        content: "";
      }

      p {
        &:first-child {
          color: #999;
        }

        &:nth-child(2) {
          color: $priceColor;
          margin-top: 10px;
        }

        &:last-child {
          color: #666;
          margin-top: 10px;

          i {
            color: $xtxColor;
            font-size: 14px;
            margin-right: 2px;
          }

          &:hover {
            color: $xtxColor;
            cursor: pointer;
          }
        }
      }
    }
  }
}

.goods-tabs {
  min-height: 600px;
  background: #fff;

  nav {
    height: 70px;
    line-height: 70px;
    display: flex;
    border-bottom: 1px solid #f5f5f5;

    a {
      padding: 0 40px;
      font-size: 18px;
      position: relative;

      >span {
        color: $priceColor;
        font-size: 16px;
        margin-left: 10px;
      }
    }
  }
}

.goods-detail {
  padding: 40px;

  .attrs {
    display: flex;
    flex-wrap: wrap;
    margin-bottom: 30px;

    li {
      display: flex;
      margin-bottom: 10px;
      width: 50%;

      .dt {
        width: 100px;
        color: #999;
      }

      .dd {
        flex: 1;
        color: #666;
      }
    }
  }

  >img {
    width: 100%;
  }
}

.bread-container {
  padding: 25px 0;
}

.btn {
  margin-top: 20px;
}
</style>
