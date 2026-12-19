<script setup lang="ts">
import { getCategoryFilter, getSubCategory } from '@/api/category';
import { computed, onMounted, ref } from 'vue'
import { onBeforeRouteUpdate, useRoute } from 'vue-router';
import GoodsItem from '@/component/GoodsItem.vue'

interface SubCategoryReq {
  categoryId: string
  page: number
  pageSize: number
  sortField: SubSortField
}


const categoryData = ref<Awaited<ReturnType<typeof getCategoryFilter>>>();
const goodList = ref<Awaited<ReturnType<typeof getSubCategory>>['items']>();
const route = useRoute();
// 分类数据请求代次：连续切换二级分类时旧的面包屑响应晚回来会被丢弃
let categorySeq = 0;
async function getCategoryData(id = route.params.id){
    if(typeof id !== 'string' || id.length === 0) {
        throw new Error();
    }
    reqData.value.categoryId = id;
    const mySeq = ++categorySeq;
    const res = await getCategoryFilter({id})
    if (mySeq !== categorySeq) return;
    categoryData.value = res;
}

type SubSortField = 'publishTime' | 'orderNum' | 'evaluateNum';

const reqData = ref<SubCategoryReq>({
  categoryId: '', // 从路由参数解析后赋值
  page: 1,
  pageSize: 20,
  sortField: 'publishTime',
});

// loading: 请求中；finished: 已到最后一页；disabled: 滚动加载开关
const loading = ref(false);
const finished = ref(false);
const disabled = computed(() => loading.value || finished.value);

// 请求代次：切 tab 后旧请求晚回来会因代次对不上被丢弃
let seq = 0;

async function getGoodList(){
  const mySeq = ++seq;
  loading.value = true;
  try {
    const res = await getSubCategory(reqData.value);
    if (mySeq !== seq) return;
    console.log(res);
    goodList.value = res.items ?? [];
  } finally {
    if (mySeq === seq) loading.value = false;
  }
}

// tab切换回调
function tabChange() {
  console.log('tab切换了', reqData.value.sortField);
  reqData.value.page = 1;
  finished.value = false;
  goodList.value = [];
  getGoodList();
}

async function load(){
  if (disabled.value) return;
  const mySeq = ++seq;
  loading.value = true;
  try {
    console.log('加载更多数据咯');
    // 获取下一页的数据
    const nextPage = reqData.value.page + 1;
    const res = await getSubCategory({ ...reqData.value, page: nextPage });
    if (mySeq !== seq) return;
    if(!goodList.value || !res.items) return;
    // 请求成功后才推进 page
    reqData.value.page = nextPage;
    goodList.value = [...goodList.value, ...res.items];
    // 加载完毕 停止监听
    if (res.items.length === 0) finished.value = true;
  } finally {
    if (mySeq === seq) loading.value = false;
  }
}

onMounted(() => {
    getCategoryData();
    getGoodList();
})

onBeforeRouteUpdate((to) => {
  reqData.value.page = 1;
  goodList.value = [];
  finished.value = false;
  getCategoryData(to.params.id);
  getGoodList();
})

</script>

<template>
<div class="container">
    <div class="bread-container">
      <el-breadcrumb separator=">">
        <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
        <el-breadcrumb-item :to="{ path: `/category/${categoryData?.parentId}` }">{{ categoryData?.parentName }}
        </el-breadcrumb-item>
        <el-breadcrumb-item>{{ categoryData?.name }}</el-breadcrumb-item>
      </el-breadcrumb>
    </div>
    <div class="sub-container">
      <el-tabs v-model="reqData.sortField" @tab-change="tabChange">
        <el-tab-pane label="最新商品" name="publishTime"></el-tab-pane>
        <el-tab-pane label="最高人气" name="orderNum"></el-tab-pane>
        <el-tab-pane label="评论最多" name="evaluateNum"></el-tab-pane>
      </el-tabs>
      <!-- v-infinite-scroll="load" :infinite-scroll-disabled="disabled"是element plus自带的无线滚动触发器 -->
      <div class="body" v-infinite-scroll="load" :infinite-scroll-disabled="disabled">
        <!-- 商品列表-->
        <GoodsItem v-for="goods in goodList" :goods="goods" :key="goods.id" />
      </div>
    </div>
</div>
</template>

<style scoped lang="scss">
.bread-container {
  padding: 25px 0;
  color: #666;
}

.sub-container {
  padding: 20px 10px;
  background-color: #fff;

  .body {
    display: flex;
    flex-wrap: wrap;
    padding: 0 10px;
  }

  .goods-item {
    display: block;
    width: 220px;
    margin-right: 20px;
    padding: 20px 30px;
    text-align: center;

    img {
      width: 160px;
      height: 160px;
    }

    p {
      padding-top: 10px;
    }

    .name {
      font-size: 16px;
    }

    .desc {
      color: #999;
      height: 29px;
    }

    .price {
      color: $priceColor;
      font-size: 20px;
    }
  }

  .pagination-container {
    margin-top: 20px;
    display: flex;
    justify-content: center;
  }


}
</style>