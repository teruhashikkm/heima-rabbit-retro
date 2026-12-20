
<script setup lang="ts">
import { onMounted, ref } from 'vue';

import HomePanel from './BaseComponents/HomePanel.vue'
import GoodsItem from '@/component/GoodsItem.vue'

import { getGoods } from '@/api/home.ts'

const goodsProduct = ref<Awaited<ReturnType<typeof getGoods>>>()
onMounted(async ()=>{
    goodsProduct.value = await getGoods();
})
</script>

<template>
<div class="home-product">
    <HomePanel :title="cate.name ?? '' " :subTitle="''" v-for="cate in goodsProduct" :key="cate.id">
        <div class="box">
            <RouterLink class="cover" :to="`/category/${cate.id}`">
            <img v-img-lazy="cate.picture" />
            <strong class="label">
                <span>{{ cate.name }}馆</span>
                <span>{{ cate.saleInfo }}</span>
            </strong>
            </RouterLink>
            <ul class="goods-list">
            <li v-for="goods in cate.goods" :key="goods.id">
                <GoodsItem :goods="goods" />
            </li>
            </ul>
        </div>
    </HomePanel>
</div>
</template>

<style scoped lang="scss">
.home-product {
  background: #fff;
  .sub {
    margin-bottom: 2px;

    a {
      padding: 2px 12px;
      font-size: 16px;
      border-radius: 4px;

      &:hover {
        background: $xtxColor;
        color: #fff;
      }

      &:last-child {
        margin-right: 80px;
      }
    }
  }

  .box {
    display: flex;

    .cover {
      width: 240px;
      height: 610px;
      margin-right: 10px;
      position: relative;

      img {
        width: 100%;
        height: 100%;
        object-fit: cover; // 素材比例和 240x610 不完全一致时也不拉伸
      }

      .label {
        width: 188px;
        height: 66px;
        display: flex;
        font-size: 18px;
        color: #fff;
        line-height: 66px;
        font-weight: normal;
        position: absolute;
        left: 0;
        top: 50%;
        transform: translate3d(0, -50%, 0);

        span {
          text-align: center;

          &:first-child {
            width: 76px;
            background: rgba(0, 0, 0, 0.9);
          }

          &:last-child {
            flex: 1;
            background: rgba(0, 0, 0, 0.7);
          }
        }
      }
    }

    .goods-list {
      width: 990px;
      display: flex;
      flex-wrap: wrap;

      li {
        width: 240px;
        height: 300px;
        margin-right: 10px;
        margin-bottom: 10px;

        &:nth-last-child(-n + 4) {
          margin-bottom: 0;
        }

        &:nth-child(4n) {
          margin-right: 0;
        }
      }
    }


  }
}
</style>