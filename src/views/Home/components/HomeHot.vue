
<script setup lang="ts">
import { getHot } from '@/api/home.ts';
import HomePanel from './BaseComponents/HomePanel.vue'
import { onMounted, ref } from 'vue'

// 获取数据
const hotList = ref<Awaited<ReturnType<typeof getHot>>>()

async function getNewList () {
  const res = await getHot();
  hotList.value = res;
}

onMounted(() => getNewList())

</script>

<template>
    <HomePanel title="人气推荐" sub-title="人气爆款 不容错过">
        <ul class="goods-list">
            <li v-for="item in hotList" :key="item.id">
                <RouterLink :to="`/detail/${item.id}`">
                    <img v-img-lazy="item.picture" alt="">
                    <p class="name">{{ item.title }}</p>
                    <p class="desc">{{ item.alt }}</p>
                </RouterLink>
            </li>
        </ul>
    </HomePanel>
</template>

<style scoped lang="scss">
.goods-list {
  display: flex;
  height: 406px;
  gap: 10px;
  li {
    width: 306px;
    height: 406px;

    transition: all .5s;
    
    &:hover {
      transform: translate3d(0, -3px, 0);
      box-shadow: 0 3px 8px rgb(0 0 0 / 20%);
    }

    img {
      width: 306px;
      height: 306px;
    }
    p {
      font-size: 22px;
      padding-top: 12px;
      text-align: center;
      text-overflow: ellipsis;
      overflow: hidden;
      white-space: nowrap;
    }

    .desc {
      color: #999;
      font-size: 18px;
    }
  }
}
</style>