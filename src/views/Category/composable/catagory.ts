// 封装分类数据业务相关代码
import { onMounted, ref } from 'vue'
import { getCategoryById } from '@/api/category'
import { useRoute } from 'vue-router'
import { onBeforeRouteUpdate } from 'vue-router'

export function useCategory () {
  // 获取分类数据
  const categoryData = ref<Awaited<ReturnType<typeof getCategoryById>>>({});
  const route = useRoute()
  async function getCategory(id = route.params.id) {
    if (typeof id !== 'string' || id.length === 0) {
      throw new Error(`invalid route param "id": ${JSON.stringify(id)}`)
    }
    const res = await getCategoryById({id});
    categoryData.value = res;
  }
  onMounted(() => getCategory())

  // 目标:路由参数变化的时候 可以把分类数据接口重新发送
  onBeforeRouteUpdate((to) => {
    // 存在问题：使用最新的路由参数请求最新的分类数据
    getCategory(to.params.id)
  })
  return {
    categoryData
  }
}