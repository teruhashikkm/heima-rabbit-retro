<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { ApiResult } from '@/types/schema'

type GoodsDetail = ApiResult<'/goods', 'get'>
type Sku = NonNullable<GoodsDetail['skus']>[number]

const props = defineProps<{
  goods: GoodsDetail
}>()

const emit = defineEmits<{
  change: [sku: Sku | null]
}>()

// 规格数据归一化：模板只消费确定类型
const specs = computed(() =>
  (props.goods.specs ?? []).map((spec, si) => ({
    id: spec.id ?? `spec-${si}`,
    name: spec.name ?? '',
    values: (spec.values ?? []).map((val, vi) => {
      const name = val.name ?? ''
      return {
        key: name || `value-${vi}`,
        name,
        picture: typeof val.picture === 'string' ? val.picture : '',
      };
    }),
  }))
);

const specNames = computed(() => specs.value.map(spec => spec.name))

// 规格值组合索引：key 为「规格名:值名」按规格顺序用 | 拼接的子集，只收有库存的真实 sku
const skuIndex = computed(() => {
  const names = specNames.value
  const index = new Map<string, Sku>()
  for (const sku of props.goods.skus ?? []) {
    if (!sku.inventory) continue
    // 按商品展示的规格名从 sku.specs 里取值，sku 多出的规格忽略
    const values = names.map(name => {
      const spec = sku.specs?.find(item => {
        return item.name === name
      })
      return spec?.valueName ?? ''
    })
    // 有任何一个规格取不到值，说明这条 sku 不完整，跳过
    if (values.some(value => {
      return !value
    })) continue
    // 2^n：n 个规格的所有子集数量（含空集），所以 mask 取 1 ~ 该值 - 1 正好是全部非空子集
    const subsetCount = 1 << names.length
    for (let mask = 1; mask < subsetCount; mask++) {
      const key = names
        .map((name, i) => {
          // mask 的第 i 位表示取不取第 i 个规格，非 0 即选中
          const picked = mask & (1 << i)
          return picked ? `${name}:${values[i]}` : ''
        })
        .filter(Boolean)
        .join('|')
      index.set(key, sku)
    }
  }
  return index
})

// 当前选中：规格名 -> 值名
const selected = ref<Record<string, string>>({})

function isSelected(specName: string, valueName: string) {
  return selected.value[specName] === valueName
}

// 其他已选值固定时，该值能否被某个有库存的真实 sku 满足
function isDisabled(specName: string, valueName: string) {
  if (isSelected(specName, valueName)) return false
  const parts: string[] = []
  for (const spec of specs.value) {
    const value = spec.name === specName ? valueName : selected.value[spec.name]
    if (value) parts.push(`${spec.name}:${value}`)
  }
  return !skuIndex.value.has(parts.join('|'))
}

function clickValue(specName: string, valueName: string) {
  if (isDisabled(specName, valueName)) return
  if (isSelected(specName, valueName)) {
    delete selected.value[specName]
  } else {
    selected.value[specName] = valueName
  }
}

// 选满后匹配唯一 sku；无规格的商品直接取第一个有库存 sku
const matchedSku = computed<Sku | null>(() => {
  if (specs.value.length === 0) {
    return (props.goods.skus ?? []).find(sku => sku.inventory) ?? null
  }
  const names = specNames.value
  if (names.some(name => !selected.value[name])) return null
  const key = names.map(name => `${name}:${selected.value[name]}`).join('|')
  return skuIndex.value.get(key) ?? null
})

watch(
  matchedSku,
  sku => emit('change', sku),
  { immediate: true }
)
</script>

<template>
  <div class="goods-sku">
    <dl v-for="spec in specs" :key="spec.id">
      <dt>{{ spec.name }}</dt>
      <dd>
        <template v-for="val in spec.values" :key="val.key">
          <img
            v-if="val.picture"
            :src="val.picture"
            :alt="val.name"
            :class="{ selected: isSelected(spec.name, val.name), disabled: isDisabled(spec.name, val.name) }"
            @click="clickValue(spec.name, val.name)"
          />
          <span
            v-else
            :class="{ selected: isSelected(spec.name, val.name), disabled: isDisabled(spec.name, val.name) }"
            @click="clickValue(spec.name, val.name)"
          >{{ val.name }}</span>
        </template>
      </dd>
    </dl>
  </div>
</template>

<style scoped lang="scss">
@mixin sku-state-mixin {
  border: 1px solid #e4e4e4;
  margin-right: 10px;
  cursor: pointer;

  &.selected {
    border-color: $xtxColor;
  }

  &.disabled {
    opacity: 0.6;
    border-style: dashed;
    cursor: not-allowed;
  }
}

.goods-sku {
  padding-left: 10px;
  padding-top: 20px;

  dl {
    display: flex;
    padding-bottom: 20px;
    align-items: center;

    dt {
      width: 50px;
      color: #999;
    }

    dd {
      flex: 1;
      color: #666;

      >img {
        width: 50px;
        height: 50px;
        margin-bottom: 4px;
        @include sku-state-mixin;
      }

      >span {
        display: inline-block;
        height: 30px;
        line-height: 28px;
        padding: 0 20px;
        margin-bottom: 4px;
        @include sku-state-mixin;
      }
    }
  }
}
</style>
