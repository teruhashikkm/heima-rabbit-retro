import { ref } from 'vue'
import { defineStore } from 'pinia'
import { getCategoryHead } from '@/api/category'
import type { ApiResult } from '@/types/schema'

export const useCategoryStore = defineStore('category', () => {
  const categories = ref<
    Awaited<ReturnType<typeof getCategoryHead>>
  >()

  async function getCategory() {
    categories.value = await getCategoryHead();
  }

  return { categories, getCategory }
})