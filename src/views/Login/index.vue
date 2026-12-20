<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/userStore'

const userStore = useUserStore()
const router = useRouter()
const route = useRoute()

interface LoginForm {
  account: string
  password: string
  agree: boolean
}

// 1. 准备表单对象
const form = ref<LoginForm>({
  account: '18610848230',
  password: '123456',
  agree: true,
})

// 2. 准备校验规则
const rules: FormRules<LoginForm> = {
  account: [
    { required: true, message: '用户名不能为空', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '密码不能为空', trigger: 'blur' },
    { min: 6, max: 14, message: '密码长度为6-14个字符', trigger: 'blur' },
  ],
  agree: [
    {
      validator: (_rule, value, callback) => {
        if (value) {
          callback()
        } else {
          callback(new Error('请勾选协议'))
        }
      },
    },
  ],
}

// 3. 获取 form 实例做统一校验
const formRef = ref<FormInstance>()

async function doLogin() {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  const { account, password } = form.value
  try {
    await userStore.getUserInfo({ account, password })
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : '登录失败')
    return
  }
  ElMessage({ type: 'success', message: '登录成功' })
  const redirect = route.query.redirect
  // 只接受站内路径，避免开放重定向
  const target = typeof redirect === 'string' && redirect.startsWith('/') ? redirect : '/'
  router.replace(target)
}
</script>

<template>
  <div>
    <header class="login-header">
      <div class="container">
        <h1 class="logo">
          <RouterLink to="/">小兔鲜</RouterLink>
        </h1>
        <RouterLink class="entry" to="/">
          进入网站首页
          <i class="iconfont icon-angle-right"></i>
          <i class="iconfont icon-angle-right"></i>
        </RouterLink>
      </div>
    </header>
    <section class="login-section">
      <div class="wrapper">
        <nav>
          <el-button link class="login-tab">账户登录</el-button>
        </nav>
        <div class="account-box">
          <div class="form">
            <el-form
              ref="formRef"
              :model="form"
              :rules="rules"
              label-position="right"
              label-width="60px"
              status-icon
            >
              <el-form-item prop="account" label="账户">
                <el-input v-model="form.account" />
              </el-form-item>
              <el-form-item prop="password" label="密码">
                <el-input v-model="form.password" />
              </el-form-item>
              <el-form-item prop="agree" label-width="22px">
                <el-checkbox size="large" v-model="form.agree">
                  我已同意隐私条款和服务条款
                </el-checkbox>
              </el-form-item>
              <el-button size="large" class="subBtn" @click="doLogin">点击登录</el-button>
            </el-form>
          </div>
        </div>
      </div>
    </section>

    <footer class="login-footer">
      <div class="container">
        <p>
          <el-button link class="footer-link">关于我们</el-button>
          <el-button link class="footer-link">帮助中心</el-button>
          <el-button link class="footer-link">售后服务</el-button>
          <el-button link class="footer-link">配送与验收</el-button>
          <el-button link class="footer-link">商务合作</el-button>
          <el-button link class="footer-link">搜索推荐</el-button>
          <el-button link class="footer-link">友情链接</el-button>
        </p>
        <p>CopyRight &copy; 小兔鲜儿</p>
      </div>
    </footer>
  </div>
</template>

<style scoped lang="scss">
.login-header {
  background: #fff;
  border-bottom: 1px solid #e4e4e4;

  .container {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
  }

  .logo {
    width: 200px;

    a {
      display: block;
      height: 132px;
      width: 100%;
      text-indent: -9999px;
      background: url("@/assets/images/logo.png") no-repeat center 18px / contain;
    }
  }

  .entry {
    width: 120px;
    margin-bottom: 38px;
    font-size: 16px;

    i {
      font-size: 14px;
      color: $xtxColor;
      letter-spacing: -5px;
    }
  }
}

.login-section {
  background: url('@/assets/images/login-bg.png') no-repeat center / cover;
  height: 488px;
  position: relative;

  .wrapper {
    width: 380px;
    background: #fff;
    position: absolute;
    left: 50%;
    top: 54px;
    transform: translate3d(100px, 0, 0);
    box-shadow: 0 0 10px rgba(0, 0, 0, 0.15);

    nav {
      font-size: 14px;
      height: 55px;
      margin-bottom: 20px;
      border-bottom: 1px solid #f5f5f5;
      display: flex;
      padding: 0 40px;
      text-align: right;
      align-items: center;

      .login-tab {
        flex: 1;
        height: auto;
        padding: 0;
        font-size: 18px;
        line-height: 1;
        font-weight: normal;
        text-align: center;
        --el-button-text-color: #333;
        --el-button-hover-link-text-color: #333;
      }
    }
  }
}

.login-footer {
  padding: 30px 0 50px;
  background: #fff;

  p {
    text-align: center;
    color: #999;
    padding-top: 20px;

    .footer-link {
      height: auto;
      padding: 0 10px;
      font-size: inherit;
      font-weight: normal;
      line-height: 1;
      vertical-align: baseline;
      --el-button-text-color: #999;
      --el-button-hover-link-text-color: #999;

      & ~ .footer-link {
        border-left: 1px solid #ccc;
      }
    }
  }
}

.account-box {
  .form {
    padding: 0 20px 20px 20px;
  }
}

.subBtn {
  background: $xtxColor;
  width: 100%;
  color: #fff;
}
</style>
