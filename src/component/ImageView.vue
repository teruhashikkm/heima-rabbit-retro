<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{
  imageList: string[]
}>()

// 当前显示的大图下标
const activeIndex = ref(0)

// 鼠标移入小图切换大图
function selectImage(i: number) {
  activeIndex.value = i
}

// 图片列表变化（例如切换商品）时回到第一张，避免下标越界
watch(() => props.imageList, () => {
  activeIndex.value = 0
})
</script>

<template>
  <div class="goods-image">
    <!-- 大图 -->
    <div class="middle">
      <img :src="imageList[activeIndex] ?? ''" alt="" />
      <!-- 放大镜滑块待接 -->
    </div>
    <!-- 小图列表 -->
    <ul class="small">
      <li
        v-for="(img, i) in imageList"
        :key="img"
        :class="{ active: i === activeIndex }"
        @mouseover="selectImage(i)"
      >
        <img :src="img" alt="" />
      </li>
    </ul>
    <!-- 放大镜大图待接 -->
  </div>
</template>

<style scoped lang="scss">
.goods-image {
  width: 480px;
  height: 400px;
  position: relative;
  display: flex;

  .middle {
    width: 400px;
    height: 400px;
    background: #f5f5f5;

    >img {
      width: 100%;
      height: 100%;
      object-fit: contain;
    }
  }

  .small {
    width: 80px;
    margin: 0;
    padding: 0;
    list-style: none;

    li {
      width: 68px;
      height: 68px;
      margin-left: 12px;
      margin-bottom: 15px;
      cursor: pointer;
      border: 2px solid transparent;
      box-sizing: border-box;

      &:hover,
      &.active {
        border-color: $xtxColor;
      }

      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
        display: block;
      }
    }
  }
}
</style>
