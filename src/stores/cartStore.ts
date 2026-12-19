import { computed } from 'vue'
import { defineStore } from 'pinia'
import { useLocalStorage } from '@vueuse/core'
import {
  insertCart,
  findNewCartList,
  deleteCart,
  updateCart,
  selectCart,
  mergeLocalCart,
} from '@/api/cart'
import { useUserStore } from '@/stores/userStore'
import type { ApiResult } from '@/types/schema'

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

type CartItemVO = ApiResult<'/member/cart', 'get'>[number]

// 接口条目归一化成页面使用的 CartItem（price 接口是字符串，转成数字）
function toCartItem(vo: CartItemVO): CartItem {
  return {
    id: vo.id ?? '',
    name: vo.name ?? '',
    picture: vo.picture ?? '',
    price: Number(vo.price ?? vo.nowPrice ?? 0),
    count: vo.count ?? 1,
    skuId: vo.skuId ?? '',
    attrsText: vo.attrsText ?? '',
    selected: Boolean(vo.selected),
  }
}

export const useCartStore = defineStore('cart', () => {
  const userStore = useUserStore()

  // 离线购物车：持久化到 localStorage，刷新不丢；登录后由接口数据覆盖
  const cartList = useLocalStorage<CartItem[]>('cartList', [])

  // 拉取服务端购物车并覆盖本地
  async function updateNewList() {
    const res = await findNewCartList()
    cartList.value = res.map(toCartItem)
  }

  // 加入购物车：登录后走接口，未登录同 skuId 累加数量
  async function addCart(goods: CartItem) {
    if (userStore.isLogin) {
      await insertCart({ skuId: goods.skuId, count: goods.count })
      await updateNewList()
      return
    }
    const item = cartList.value.find((item) => item.skuId === goods.skuId)
    if (item) {
      item.count += goods.count
    } else {
      cartList.value.push({ ...goods })
    }
  }

  // 删除
  async function delCart(skuId: string) {
    if (userStore.isLogin) {
      await deleteCart({ ids: [skuId] })
      await updateNewList()
      return
    }
    cartList.value = cartList.value.filter((item) => item.skuId !== skuId)
  }

  // 修改数量
  async function changeCount(skuId: string, count: number) {
    if (userStore.isLogin) {
      await updateCart(skuId, { count })
      await updateNewList()
      return
    }
    const item = cartList.value.find((item) => item.skuId === skuId)
    if (item) {
      item.count = count
    }
  }

  // 单选
  async function singleCheck(skuId: string, selected: boolean) {
    if (userStore.isLogin) {
      await updateCart(skuId, { selected })
      await updateNewList()
      return
    }
    const item = cartList.value.find((item) => item.skuId === skuId)
    if (item) {
      item.selected = selected
    }
  }

  // 全选 / 取消全选
  async function allCheck(selected: boolean) {
    if (userStore.isLogin) {
      const ids = cartList.value.map((item) => item.skuId)
      if (ids.length === 0) return
      await selectCart({ ids, selected })
      await updateNewList()
      return
    }
    cartList.value.forEach((item) => {
      item.selected = selected
    })
  }

  // 合并本地离线购物车（登录成功后调用，空车不请求）
  async function mergeCart() {
    const items = cartList.value.map(({ skuId, selected, count }) => ({
      skuId,
      selected,
      count,
    }))
    if (items.length === 0) return
    await mergeLocalCart(items)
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
    updateNewList,
    mergeCart,
    addCart,
    delCart,
    changeCount,
    singleCheck,
    allCheck,
    clearCart,
  }
})
