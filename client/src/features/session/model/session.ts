import { readonly, ref } from 'vue'

const loggedIn = ref(false)
const oneTimeCode = ref(false)

export function useSession() {
  return {
    isLoggedIn: readonly(loggedIn),
    isOneTimeCodeEnabled: readonly(oneTimeCode),
    login: () => {
      loggedIn.value = true
    },
    logout: () => {
      loggedIn.value = false
    },
    setOneTimeCode: (enabled: boolean) => {
      oneTimeCode.value = enabled
    },
  }
}
