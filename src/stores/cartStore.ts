import { computed } from 'vue'
import { defineStore } from 'pinia'
import { useLocalStorage } from '@vueuse/core'

export interface CartItem {
  id: string
  name: string
  picture: string
  price: number
  count: number
  skuId: string
  attrsText?: string
  selected: boolean
}

export const useCartStore = defineStore('cart', () => {
  // 离线购物车：持久化到 localStorage，刷新不丢
  const cartList = useLocalStorage<CartItem[]>('cartList', [])

  // 加入购物车：同 skuId 累加数量，否则追加
  function addCart(goods: CartItem) {
    const item = cartList.value.find((item) => item.skuId === goods.skuId)
    if (item) {
      item.count += goods.count
    } else {
      cartList.value.push({ ...goods })
    }
  }

  // 删除
  function delCart(skuId: string) {
    cartList.value = cartList.value.filter((item) => item.skuId !== skuId)
  }

  // 单选
  function singleCheck(skuId: string, selected: boolean) {
    const item = cartList.value.find((item) => item.skuId === skuId)
    if (item) {
      item.selected = selected
    }
  }

  // 全选 / 取消全选
  function allCheck(selected: boolean) {
    cartList.value.forEach((item) => {
      item.selected = selected
    })
  }

  // 清空
  function clearCart() {
    cartList.value = []
  }

  // 计算属性
  // 总数量
  const allCount = computed(() =>
    cartList.value.reduce((sum, item) => sum + item.count, 0)
  )

  // 总价
  const allPrice = computed(() =>
    cartList.value.reduce((sum, item) => sum + item.count * item.price, 0)
  )

  // 已选数量
  const selectedCount = computed(() =>
    cartList.value
      .filter((item) => item.selected)
      .reduce((sum, item) => sum + item.count, 0)
  )

  // 已选总价
  const selectedPrice = computed(() =>
    cartList.value
      .filter((item) => item.selected)
      .reduce((sum, item) => sum + item.count * item.price, 0)
  )

  // 是否全选（空车不算全选）
  const isAll = computed(() =>
    cartList.value.length > 0 && cartList.value.every((item) => item.selected)
  )

  return {
    cartList,
    allCount,
    allPrice,
    selectedCount,
    selectedPrice,
    isAll,
    addCart,
    delCart,
    singleCheck,
    allCheck,
    clearCart,
  }
})
