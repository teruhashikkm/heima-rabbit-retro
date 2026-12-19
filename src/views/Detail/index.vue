
<script setup lang="ts">
import { getDetail } from '@/api/detail';
import {computed, onMounted, ref} from 'vue'
import { useRoute } from 'vue-router'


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


</script>

<template>
<div class="detail-container">
    <div class="container breadcrumb" v-if="breadcrumb">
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
    <div class="container goods-info">
        <div class="detail-area">
            <div class="photo-area">
                <div class="detail-photo"></div>
                <div class="thumbnails"></div>
            </div>
            <!-- 下面这个换dl -->
            <div class="meta-area"></div>
        </div>
        <div class="info-area">
            <div class="title"></div>
            <div class="sub-title"></div>
            
        </div>
    </div>
</div>
</template>

<style scoped lang="scss">
.detail-container {
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 20px;
    .breadcrumb {
        padding: 15px 0px;
    }
    .goods-info {
        background-color: #fff;
    }
}

</style>