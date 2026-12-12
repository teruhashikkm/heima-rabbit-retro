
<script setup lang="ts">
import { findNew } from '@/api/home.ts';
import HomePanel from './BaseComponents/HomePanel.vue'
import { onMounted, ref } from 'vue'

// 获取数据
const newList = ref<Awaited<ReturnType<typeof findNew>>>()

async function getNewList () {
  const res = await findNew();
  newList.value = res;
}

onMounted(() => getNewList())

</script>

<template>
    <HomePanel title="新鲜好物" sub-title="新鲜出炉 品质靠谱">
        <ul class="goods-list">
            <li v-for="item in newList" :key="item.id">
                <RouterLink :to="`/detail/${item.id}`">
                    <img :src="item.picture" alt="">
                    <p class="name">{{ item.name }}</p>
                    <p class="price">&yen;{{ item.price }}</p>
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

    background: #f0f9f4;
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

    .price {
      color: $priceColor;
    }
  }
}
</style>