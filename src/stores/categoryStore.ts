import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { getCategoryAPI } from '@/api/category'
export const useCategoryStore = defineStore('category', () => { 
    const categories = ref<string[]>([])
    async function getCategory() {
        categories.value = (await getCategoryAPI()).map((e)=> {

        }
    }

  return {getCategory}
})
