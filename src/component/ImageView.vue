<script setup lang="ts">
import { useMouseInElement } from '@vueuse/core';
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

// 2. 获取鼠标相对位置
const bigImg = ref<HTMLElement>()
const { elementX, elementY, isOutside } = useMouseInElement(bigImg)

const left = ref(0)
const top = ref(0)
const positionX = ref(0)
const positionY = ref(0)

watch([elementX, elementY, isOutside], ()=>{
  if (isOutside.value) return;
  if(elementX.value>100 || elementX.value<=300) {
    left.value = elementX.value - 100;
  }
  if(elementY.value>100 || elementY.value<=300) {
    top.value = elementY.value - 100;
  }
  if(elementX.value<=100) {
    left.value = 0;
  }
  if(elementX.value>300) {
    left.value = 200;
  }
  if(elementY.value<=100) {
    top.value = 0;
  }
  if(elementY.value>300) {
    top.value = 200;
  }
  // 我们显示是要展示xy的右下区域
  // 写负数是因为要把图片往左上挪, 让那个区域对准取的范围
  positionX.value = -left.value * 2;
  positionY.value = -top.value * 2;
})
</script>

<template>
  <div class="goods-image">
    <!-- 大图 -->
    <div class="middle" ref="bigImg">
      <img :src="imageList[activeIndex] ?? ''" alt="" />
      <!-- 放大镜滑块待接 -->
      <div class="layer" v-show="!isOutside" :style="{ left: `${left}px`, top: `${top}px` }"></div>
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
    <div class="large" :style="[
      {
        backgroundImage: `url(${imageList[activeIndex]})`,
        backgroundPositionX: `${positionX}px`,
        backgroundPositionY: `${positionY}px`,
      },
    ]" v-show="!isOutside"></div>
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
    position: relative;

    >img {
      width: 100%;
      height: 100%;
      object-fit: contain;
    }
  }

  .layer {
    width: 200px;
    height: 200px;
    background: rgba(0, 0, 0, 0.2);
    position: absolute;
    left: 0;
    top: 0;
  }

  .large {
    position: absolute;
    top: 0;
    left: 412px;
    width: 400px;
    height: 400px;
    z-index: 500;
    box-shadow: 0 0 10px rgba(0, 0, 0, 0.1);
    background-repeat: no-repeat;
    background-size: 800px 800px;
    background-color: #f8f8f8;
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
