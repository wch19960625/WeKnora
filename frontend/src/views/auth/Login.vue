<template>
  <div class="login-container">
    <!-- 顶部导航栏 -->
    <header class="login-header">
      <div class="header-content">
        <div class="logo-area">
          <div class="sgcc-logo">
            <svg viewBox="0 0 40 40" class="logo-icon">
              <circle cx="20" cy="20" r="18" fill="#00A651" />
              <path d="M12 20 L18 14 L24 20 L18 26 Z" fill="white" />
              <path d="M20 12 L26 18 L20 24 L14 18 Z" fill="white" opacity="0.8" />
            </svg>
          </div>
          <div class="logo-text">
            <h1 class="company-name">国网江西超高压公司</h1>
            <p class="system-name">智能知识库系统</p>
          </div>
        </div>
        <div class="header-actions">
          <div class="language-switch">
            <button @click="toggleLanguageMenu" class="lang-btn">
              <span class="lang-flag">{{ currentLangOption?.flag }}</span>
              <span class="lang-name">{{ currentLangOption?.shortLabel }}</span>
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <polyline points="6 9 12 15 18 9" />
              </svg>
            </button>
            <div v-if="showLanguageMenu" class="lang-dropdown">
              <div v-for="lang in languageOptions" :key="lang.value" 
                   @click="selectLanguage(lang.value)"
                   class="lang-option" :class="{ active: currentLanguage === lang.value }">
                <span class="lang-flag">{{ lang.flag }}</span>
                <span class="lang-label">{{ lang.label }}</span>
                <span v-if="currentLanguage === lang.value" class="check-icon">✓</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </header>

    <!-- 主内容区 -->
    <main class="login-main">
      <!-- 左侧展示区 -->
      <div class="showcase-area">
        <div class="showcase-content">
          <div class="brand-section">
            <h2 class="brand-title">智能知识库</h2>
            <p class="brand-subtitle">基于大语言模型的企业级知识管理平台</p>
          </div>
          
          <div class="feature-list">
            <div class="feature-item">
              <div class="feature-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
                  <polyline points="14 2 14 8 20 8" />
                </svg>
              </div>
              <div class="feature-text">
                <h3>多模态文档解析</h3>
                <p>支持 PDF、Word、Excel 等多种格式智能解析</p>
              </div>
            </div>
            
            <div class="feature-item">
              <div class="feature-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="11" cy="11" r="8" />
                  <path d="m21 21-4.35-4.35" />
                </svg>
              </div>
              <div class="feature-text">
                <h3>智能语义检索</h3>
                <p>基于向量的精准语义搜索与混合检索</p>
              </div>
            </div>
            
            <div class="feature-item">
              <div class="feature-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
                </svg>
              </div>
              <div class="feature-text">
                <h3>RAG 智能问答</h3>
                <p>基于知识库的精准问答与智能对话</p>
              </div>
            </div>
            
            <div class="feature-item">
              <div class="feature-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M12 2L2 7l10 5 10-5-10-5z" />
                  <path d="M2 17l10 5 10-5" />
                  <path d="M2 12l10 5 10-5" />
                </svg>
              </div>
              <div class="feature-text">
                <h3>知识图谱构建</h3>
                <p>自动构建知识图谱，实现知识关联</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧登录区 -->
      <div class="login-area">
        <div class="login-card">
          <div class="card-header">
            <h2 class="login-title">用户登录</h2>
            <p class="login-subtitle">请使用您的账号密码登录系统</p>
          </div>

          <div class="card-body">
            <t-form ref="formRef" :data="formData" :rules="formRules" @submit="handleLogin" layout="vertical">
              <t-form-item label="账号" name="account">
                <t-input 
                  v-model="formData.account" 
                  placeholder="请输入账号" 
                  type="text"
                  autocomplete="username" 
                  size="large" 
                  :disabled="loading"
                  class="login-input"
                >
                  <template #prefix-icon>
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="input-icon">
                      <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
                      <circle cx="12" cy="7" r="4" />
                    </svg>
                  </template>
                </t-input>
              </t-form-item>

              <t-form-item label="密码" name="password" class="password-form-item">
                <t-input 
                  v-model="formData.password" 
                  placeholder="请输入密码" 
                  type="password"
                  autocomplete="current-password" 
                  size="large" 
                  :disabled="loading"
                  @enter="handleLogin"
                  class="login-input"
                >
                  <template #prefix-icon>
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="input-icon">
                      <rect x="3" y="11" width="18" height="11" rx="2" ry="2" />
                      <path d="M7 11V7a5 5 0 0 1 10 0v4" />
                    </svg>
                  </template>
                </t-input>
              </t-form-item>

              <t-button 
                type="submit" 
                theme="primary" 
                size="large" 
                block 
                :loading="loading" 
                class="login-btn"
              >
                {{ loading ? '登录中...' : '登 录' }}
              </t-button>
            </t-form>
          </div>

          <div class="card-footer">
            <p class="footer-text">© {{ currentYear }} 国网江西超高压公司</p>
          </div>
        </div>
      </div>
    </main>

    <!-- 底部信息 -->
    <footer class="login-footer">
      <p>技术支持：国网江西超高压公司信息通信分公司</p>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { login, getAuthConfig } from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const { t, locale } = useI18n()

const currentYear = new Date().getFullYear()

// 表单引用
const formRef = ref()

// 状态管理
const loading = ref(false)
const showLanguageMenu = ref(false)

// 语言选项
const languageOptions = [
  { value: 'zh-CN', label: '简体中文', shortLabel: '中文', flag: '🇨🇳' },
  { value: 'en-US', label: 'English', shortLabel: 'EN', flag: '🇺🇸' },
]

const currentLanguage = computed(() => locale.value)
const currentLangOption = computed(() => languageOptions.find(l => l.value === currentLanguage.value))

// 登录表单数据
const formData = reactive({
  account: '',
  password: '',
})

// 表单验证规则
const formRules = computed(() => ({
  account: [
    { required: true, message: '请输入账号', type: 'error' },
    { min: 2, message: '账号至少2个字符', type: 'error' }
  ],
  password: [
    { required: true, message: '请输入密码', type: 'error' },
    { min: 6, message: '密码至少6个字符', type: 'error' }
  ]
}))

// 切换语言菜单
const toggleLanguageMenu = () => {
  showLanguageMenu.value = !showLanguageMenu.value
}

// 选择语言
const selectLanguage = (lang: string) => {
  locale.value = lang
  localStorage.setItem('locale', lang)
  showLanguageMenu.value = false
  MessagePlugin.success('语言设置已保存')
}

// 点击外部关闭语言菜单
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (!target.closest('.language-switch')) {
    showLanguageMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  
  // 检查是否已登录
  if (authStore.isLoggedIn) {
    router.replace('/platform/knowledge-bases')
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})

// 处理登录
const handleLogin = async () => {
  try {
    const valid = await formRef.value?.validate()
    if (valid !== true) return

    loading.value = true

    const response = await login({
      account: formData.account,
      password: formData.password,
    })

    if (response.success) {
      // 保存登录信息
      const activeTenant = response.active_tenant || response.tenant
      if (response.user && activeTenant && response.token) {
        const homeTenantIdRaw = response.user.tenant_id ?? activeTenant.id
        authStore.setUser({
          id: response.user.id,
          username: response.user.username,
          account: response.user.account || response.user.email,
          email: response.user.email,
          department: response.user.department || '',
          team: response.user.team || '',
          tenant_id: homeTenantIdRaw,
          is_system_admin: response.user.is_system_admin || false,
          can_access_all_tenants: response.user.can_access_all_tenants || false,
        })
        authStore.setToken(response.token)
        if (response.refresh_token) {
          authStore.setRefreshToken(response.refresh_token)
        }
        authStore.setTenant({
          id: String(activeTenant.id) || '',
          name: activeTenant.name || '',
          api_key: activeTenant.api_key || '',
          owner_id: response.user.id || '',
          created_at: activeTenant.created_at || new Date().toISOString(),
          updated_at: activeTenant.updated_at || new Date().toISOString()
        })
        if (Array.isArray(response.memberships)) {
          authStore.setMemberships(response.memberships)
        }
      }

      MessagePlugin.success('登录成功')
      router.replace('/platform/knowledge-bases')
    } else {
      MessagePlugin.error(response.message || '登录失败，请检查账号密码')
    }
  } catch (error: any) {
    console.error('登录错误:', error)
    MessagePlugin.error(error.message || '登录失败，请稍后重试')
  } finally {
    loading.value = false
  }
}
</script>

<style lang="less" scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e8ec 100%);
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "PingFang SC", "Microsoft YaHei", sans-serif;
}

/* 顶部导航栏 */
.login-header {
  background: #fff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  position: sticky;
  top: 0;
  z-index: 100;
}

.header-content {
  max-width: 1400px;
  margin: 0 auto;
  padding: 16px 40px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.logo-area {
  display: flex;
  align-items: center;
  gap: 16px;
}

.sgcc-logo {
  width: 48px;
  height: 48px;
}

.logo-icon {
  width: 100%;
  height: 100%;
}

.logo-text {
  display: flex;
  flex-direction: column;
}

.company-name {
  font-size: 20px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0;
  line-height: 1.3;
}

.system-name {
  font-size: 14px;
  color: #00A651;
  margin: 2px 0 0 0;
  font-weight: 500;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 16px;
}

/* 语言切换 */
.language-switch {
  position: relative;
}

.lang-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  color: #333;
  transition: all 0.2s;
  
  &:hover {
    border-color: #00A651;
    color: #00A651;
  }
}

.lang-flag {
  font-size: 16px;
}

.lang-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  min-width: 160px;
  background: #fff;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  overflow: hidden;
  z-index: 1000;
}

.lang-option {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  cursor: pointer;
  font-size: 14px;
  color: #333;
  transition: background 0.2s;
  
  &:hover {
    background: #f5f5f5;
  }
  
  &.active {
    background: #e8f5e9;
    color: #00A651;
  }
}

.check-icon {
  margin-left: auto;
  color: #00A651;
  font-weight: 600;
}

/* 主内容区 */
.login-main {
  flex: 1;
  display: flex;
  max-width: 1400px;
  margin: 0 auto;
  padding: 40px;
  gap: 60px;
  width: 100%;
}

/* 左侧展示区 */
.showcase-area {
  flex: 1;
  display: flex;
  align-items: center;
}

.showcase-content {
  width: 100%;
}

.brand-section {
  margin-bottom: 48px;
}

.brand-title {
  font-size: 42px;
  font-weight: 700;
  color: #1a1a1a;
  margin: 0 0 12px 0;
  line-height: 1.2;
}

.brand-subtitle {
  font-size: 18px;
  color: #666;
  margin: 0;
  line-height: 1.5;
}

.feature-list {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.feature-item {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 20px;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  transition: all 0.3s;
  
  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
  }
}

.feature-icon {
  width: 48px;
  height: 48px;
  background: linear-gradient(135deg, #00A651 0%, #00C853 100%);
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  
  svg {
    width: 24px;
    height: 24px;
    color: #fff;
  }
}

.feature-text {
  h3 {
    font-size: 16px;
    font-weight: 600;
    color: #1a1a1a;
    margin: 0 0 4px 0;
  }
  
  p {
    font-size: 14px;
    color: #666;
    margin: 0;
    line-height: 1.5;
  }
}

/* 右侧登录区 */
.login-area {
  width: 480px;
  display: flex;
  align-items: center;
}

.login-card {
  width: 100%;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.08);
  overflow: hidden;
}

.card-header {
  padding: 40px 40px 0;
  text-align: center;
}

.login-title {
  font-size: 28px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 8px 0;
}

.login-subtitle {
  font-size: 14px;
  color: #666;
  margin: 0;
}

.card-body {
  padding: 32px 40px;
}

.login-input {
  :deep(.t-input) {
    border-radius: 8px;
    border: 1px solid #e0e0e0;
    
    &:hover {
      border-color: #00A651;
    }
    
    &:focus-within {
      border-color: #00A651;
      box-shadow: 0 0 0 3px rgba(0, 166, 81, 0.1);
    }
  }
}

.input-icon {
  width: 18px;
  height: 18px;
  color: #999;
}

.login-btn {
  height: 48px;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 500;
  background: linear-gradient(135deg, #00A651 0%, #00C853 100%);
  border: none;
  margin-top: 0;
  
  &:hover {
    background: linear-gradient(135deg, #009648 0%, #00B84A 100%);
  }
}

/* 密码表单项给验证提示留空间 */
.password-form-item {
  margin-bottom: 8px;
  
  :deep(.t-form__help) {
    min-height: 20px;
  }
}

.card-footer {
  padding: 20px 40px;
  background: #f8f9fa;
  text-align: center;
}

.footer-text {
  font-size: 12px;
  color: #999;
  margin: 0;
}

/* 底部信息 */
.login-footer {
  background: #fff;
  border-top: 1px solid #e0e0e0;
  padding: 16px 40px;
  text-align: center;
  
  p {
    font-size: 13px;
    color: #666;
    margin: 0;
  }
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .login-main {
    gap: 40px;
    padding: 32px;
  }
  
  .brand-title {
    font-size: 36px;
  }
}

@media (max-width: 1024px) {
  .login-main {
    flex-direction: column;
    gap: 32px;
  }
  
  .showcase-area {
    order: 2;
  }
  
  .login-area {
    width: 100%;
    max-width: 480px;
    margin: 0 auto;
    order: 1;
  }
  
  .brand-section {
    margin-bottom: 32px;
  }
  
  .feature-list {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 16px;
  }
}

@media (max-width: 768px) {
  .header-content {
    padding: 12px 20px;
  }
  
  .company-name {
    font-size: 16px;
  }
  
  .system-name {
    font-size: 12px;
  }
  
  .login-main {
    padding: 20px;
  }
  
  .card-header {
    padding: 32px 24px 0;
  }
  
  .card-body {
    padding: 24px;
  }
  
  .login-title {
    font-size: 24px;
  }
  
  .brand-title {
    font-size: 28px;
  }
  
  .feature-list {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 480px) {
  .sgcc-logo {
    width: 40px;
    height: 40px;
  }
  
  .company-name {
    font-size: 14px;
  }
  
  .login-card {
    border-radius: 12px;
  }
  
  .card-header {
    padding: 24px 20px 0;
  }
  
  .card-body {
    padding: 20px;
  }
  
  .card-footer {
    padding: 16px 20px;
  }
}
</style>
