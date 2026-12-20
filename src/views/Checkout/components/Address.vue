<script setup lang="ts">
import { ref, watch } from 'vue'
import type { ApiResult } from '@/types/schema'

type PreOrder = ApiResult<'/member/order/pre', 'get'>
type PreOrderAddress = NonNullable<PreOrder['userAddresses']>[number]

const props = defineProps<{
  addressList: PreOrderAddress[]
  modelValue: PreOrderAddress | null
}>()

const emit = defineEmits<{
  'update:modelValue': [address: PreOrderAddress | null]
}>()

// 地址列表加载后，默认选中 isDefault 为 0 的地址，否则取第一条
watch(
  () => props.addressList,
  list => {
    if (!list.length || props.modelValue) return
    emit('update:modelValue', list.find(item => item.isDefault === 0) ?? list[0] ?? null)
  },
  { immediate: true }
)

// 切换地址
const showDialog = ref(false)
const activeAddress = ref<PreOrderAddress | null>(null)

function openDialog() {
  activeAddress.value = props.modelValue
  showDialog.value = true
}

function confirmAddress() {
  if (activeAddress.value) {
    emit('update:modelValue', activeAddress.value)
  }
  showDialog.value = false
}
</script>

<template>
  <h3 class="box-title">收货地址</h3>
  <div class="box-body">
    <div class="address">
      <div class="text">
        <div v-if="!modelValue" class="none">您需要先添加收货地址才可提交订单。</div>
        <ul v-else>
          <li><span>收<i />货<i />人：</span>{{ modelValue.receiver }}</li>
          <li><span>联系方式：</span>{{ modelValue.contact }}</li>
          <li><span>收货地址：</span>{{ modelValue.fullLocation }} {{ modelValue.address }}</li>
        </ul>
      </div>
      <div class="action">
        <el-button size="large" :disabled="addressList.length === 0" @click="openDialog">切换地址</el-button>
      </div>
    </div>
  </div>
  <!-- 切换地址 -->
  <el-dialog v-model="showDialog" title="切换收货地址" width="30%" center>
    <div class="addressWrapper">
      <div
        v-for="item in addressList"
        :key="item.id"
        class="text item"
        :class="{ active: activeAddress?.id === item.id }"
        @click="activeAddress = item"
      >
        <ul>
          <li><span>收<i />货<i />人：</span>{{ item.receiver }}</li>
          <li><span>联系方式：</span>{{ item.contact }}</li>
          <li><span>收货地址：</span>{{ item.fullLocation }}{{ item.address }}</li>
        </ul>
      </div>
    </div>
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmAddress">确定</el-button>
      </span>
    </template>
  </el-dialog>
</template>

<style scoped lang="scss">
.box-title {
  font-size: 16px;
  font-weight: normal;
  padding-left: 10px;
  line-height: 70px;
  border-bottom: 1px solid #f5f5f5;
}

.box-body {
  padding: 20px 0;
}

.address {
  border: 1px solid #f5f5f5;
  display: flex;
  align-items: center;

  .text {
    flex: 1;
    min-height: 90px;
    display: flex;
    align-items: center;

    .none {
      line-height: 90px;
      color: #999;
      text-align: center;
      width: 100%;
    }

    >ul {
      flex: 1;
      padding: 20px;

      li {
        line-height: 30px;

        span {
          color: #999;
          margin-right: 5px;

          >i {
            width: 0.5em;
            display: inline-block;
          }
        }
      }
    }
  }

  .action {
    width: 240px;
    text-align: center;
  }
}

.addressWrapper {
  max-height: 500px;
  overflow-y: auto;
}

.text {
  flex: 1;
  min-height: 90px;
  display: flex;
  align-items: center;

  &.item {
    border: 1px solid #f5f5f5;
    margin-bottom: 10px;
    cursor: pointer;

    &.active,
    &:hover {
      border-color: $xtxColor;
      background: lighten($xtxColor, 50%);
    }

    >ul {
      padding: 10px;
      font-size: 14px;
      line-height: 30px;
    }
  }
}
</style>
