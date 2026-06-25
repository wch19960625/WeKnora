<template>
  <t-dialog
    v-model:visible="dialogVisible"
    :header="$t('auth.changePassword') || '修改密码'"
    :confirm-btn="{ content: $t('common.confirm') || '确认修改', loading: loading }"
    :cancel-btn="{ content: $t('common.cancel') || '取消' }"
    :close-on-overlay-click="false"
    width="420px"
    @confirm="handleSubmit"
  >
    <t-form ref="formRef" :data="formData" :rules="formRules" label-width="80px">
      <t-form-item :label="$t('auth.oldPassword') || '当前密码'" name="old_password">
        <t-input
          v-model="formData.old_password"
          type="password"
          :placeholder="$t('auth.enterOldPassword') || '请输入当前密码'"
          clearable
        />
      </t-form-item>
      <t-form-item :label="$t('auth.newPassword') || '新密码'" name="new_password">
        <t-input
          v-model="formData.new_password"
          type="password"
          :placeholder="$t('auth.enterNewPassword') || '请输入新密码（至少6个字符）'"
          clearable
        />
      </t-form-item>
      <t-form-item :label="$t('auth.confirmPassword') || '确认密码'" name="confirm_password">
        <t-input
          v-model="formData.confirm_password"
          type="password"
          :placeholder="$t('auth.reEnterPassword') || '请再次输入新密码'"
          clearable
        />
      </t-form-item>
    </t-form>
  </t-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import { changePassword } from '@/api/auth'
import type { FormInstanceFunctions, FormRule } from 'tdesign-vue-next'

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'update:visible', val: boolean): void
  (e: 'success'): void
}>()

const dialogVisible = ref(false)
const loading = ref(false)
const formRef = ref<FormInstanceFunctions>()

const formData = reactive({
  old_password: '',
  new_password: '',
  confirm_password: ''
})

const { t } = useI18n()

const validateConfirmPassword = (val: string) => {
  if (!val) return { result: false, message: t('auth.confirmPassword'), type: 'error' as const }
  if (val !== formData.new_password) {
    return { result: false, message: t('auth.passwordMismatch'), type: 'error' as const }
  }
  return { result: true }
}

const formRules: Record<string, FormRule[]> = {
  old_password: [{ required: true, message: t('auth.enterOldPassword'), trigger: 'blur' }],
  new_password: [
    { required: true, message: t('auth.enterNewPassword'), trigger: 'blur' },
    { min: 6, message: t('auth.passwordMinLength'), trigger: 'blur' }
  ],
  confirm_password: [
    { required: true, message: t('auth.confirmPassword'), trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

watch(() => props.visible, (val) => {
  dialogVisible.value = val
})

watch(dialogVisible, (val) => {
  emit('update:visible', val)
  if (!val) {
    formData.old_password = ''
    formData.new_password = ''
    formData.confirm_password = ''
    formRef.value?.reset()
  }
})

const handleSubmit = async () => {
  const valid = await formRef.value?.validate()
  if (valid !== true) return

  loading.value = true
  try {
    const result = await changePassword({
      old_password: formData.old_password,
      new_password: formData.new_password
    })

    if (result.success) {
      MessagePlugin.success(t('auth.changePasswordSuccess'))
      dialogVisible.value = false
      emit('success')
      // 清除登录状态，跳转到登录页
      setTimeout(() => {
        localStorage.removeItem('auth-storage')
        window.location.href = '/login'
      }, 1500)
    } else {
      MessagePlugin.error(result.message || t('auth.changePasswordFailed'))
    }
  } catch (error: any) {
    MessagePlugin.error(error.message || t('auth.changePasswordFailed'))
  } finally {
    loading.value = false
  }
}
</script>
