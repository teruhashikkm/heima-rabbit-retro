
<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRoute } from 'vue-router'
import { useCategory } from './composable/catagory';
import GoodsItem from '@/component/GoodsItem.vue'

const route = useRoute()
const { categoryData } = useCategory()
import { getBanner } from '@/api/home'

const bannerList = ref<
  Awaited<ReturnType<typeof getBanner>>
>([]);

onMounted(async () => {
    const id = route.params.id;
    if (typeof id !== 'string' || id.length === 0) {
        throw new Error(`invalid route param "id": ${JSON.stringify(id)}`)
    }
    const res = await getBanner();
    bannerList.value = res;
})

</script>

<template>
<div class="catagory-container">
    <div class="container breadcrumb">
        <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item>{{ categoryData.name ?? '' }}</el-breadcrumb-item>
        </el-breadcrumb>
    </div>

    <div class="container">
        <el-carousel height="500px">
            <el-carousel-item v-for="item in bannerList" :key="item.id">
                <img :src="item.imgUrl" alt="">
            </el-carousel-item>
        </el-carousel>
    </div>
    <div class="container sub-container">
        <h3>全部分类</h3>
        <ul>
          <li v-for="i in categoryData.children" :key="i.id">
            <RouterLink :to="`/category/sub/${i.id}`">
              <img :src="i.picture" />
              <p>{{ i.name }}</p>
            </RouterLink>
          </li>
        </ul>
    </div>
    <div class="container sub-container ref-goods" v-for="item in categoryData.children" :key="item.id">
        <div class="head">
            <h3>- {{ item.name }}-</h3>
        </div>
        <div class="body">
            <GoodsItem v-for="good in item.goods" :goods="good" :key="good.id" />
        </div>
    </div>
</div>
</template>

<style scoped lang="scss">
.catagory-container {
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 20px;
    .breadcrumb {
        padding: 15px 0px;
    }
    .sub-container {
        background-color: #fff;
    }
    .container {
        h3 {
            font-size: 28px;
            color: #666;
            font-weight: normal;
            text-align: center;
            line-height: 100px;
        }
        ul {
            display: flex;
            padding: 0 32px;
            flex-wrap: wrap;

            li {
                width: 168px;
                height: 160px;


                a {
                text-align: center;
                display: block;
                font-size: 16px;

                img {
                    width: 100px;
                    height: 100px;
                }

                p {
                    line-height: 40px;
                }

                &:hover {
                    color: $xtxColor;
                }
                }
            }
        }
        
    }
    .ref-goods {
        position: relative;
        .body {
            display: flex;
            justify-content: space-between;
            padding: 0 40px 30px;
        }
    }
}
</style>