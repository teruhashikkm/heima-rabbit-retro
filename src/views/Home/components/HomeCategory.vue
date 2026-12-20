
<script setup lang="ts">
import { useCategoryStore } from '@/stores/categoryStore'

const categoryStore = useCategoryStore()

</script>

<template>
<div class="home-category">
    <ul class="menu">
        <li v-for="item in categoryStore.categories" :key="item.id">
            <RouterLink :to="`/category/${item.id}`">{{ item.name }}</RouterLink>
            <RouterLink v-for="i in (item.children ?? []).slice(0, 2)" :key="i.id" :to="`/category/sub/${i.id}`">{{ i.name }}</RouterLink>
        
            <div class="layer">
                <h4>分类推荐 <small>根据您的购买或浏览记录推荐</small></h4>
                <ul>
                    <li v-for="i in item.goods ?? []" :key="i.id">
                        <RouterLink :to="`/detail/${i.id}`">
                            <img :src="i.picture" alt="" />
                            <div class="info">
                                <p class="name ellipsis-2">
                                    {{ i.name }}
                                </p>
                                <p class="desc ellipsis">{{ i.desc }}</p>
                                <p class="price"><i>¥</i>{{ i.price }}</p>
                            </div>
                        </RouterLink>
                    </li>
                </ul>
            </div>
        </li>
    </ul>
</div>
</template>

<style scoped lang="scss">
.home-category {
  width: 250px;
  height: 500px;
  background: rgba(0, 0, 0, 0.8);
  position: relative;
  z-index: 99;

  .menu {
    li {
      display: flex;
      gap: 10px;
      align-items: baseline;
      padding: 0 40px;
      height: 55px;
      line-height: 55px;

      &:hover {
        background: $xtxColor;

        .layer {
          display: block;
        }
      }

      a {
        color: #fff;

        &:first-child {
          font-size: 16px;
        }
      }

      .layer {
        width: 990px;
        height: 500px;
        background: rgba(255, 255, 255, 0.8);
        position: absolute;
        left: 250px;
        top: 0;
        display: none;
        padding: 0 15px;

        h4 {
          font-size: 20px;
          font-weight: normal;
          line-height: 80px;

          small {
            font-size: 16px;
            color: #666;
          }
        }

        ul {
          display: flex;
          flex-wrap: wrap;
          gap: 10px;
          padding: 15px 0;

          li {
            width: 310px;
            height: 120px;
            border: 1px solid #eee;
            border-radius: 4px;
            background: #fff;

            &:hover {
              background: #e3f9f4;
            }

            a {
              display: flex;
              align-items: center;
              width: 100%;
              height: 100%;
              padding: 10px;

              img {
                width: 95px;
                height: 95px;
              }

              .info {
                padding-left: 10px;
                line-height: 24px;
                overflow: hidden;

                .name {
                  font-size: 16px;
                  color: #666;
                }

                .desc {
                  color: #999;
                }

                .price {
                  font-size: 22px;
                  color: $priceColor;

                  i {
                    font-size: 16px;
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
</style>