import { SESSION_EXPIRED_EVENT, warmUpBackend } from '@/services/http/client'
import { useAuthStore } from '@/stores/authStore'
import { useDataStore } from '@/stores/dataStore'
import { useSettingsStore } from '@/stores/settingsStore'

/**
 * Inicialización de la aplicación: lee ajustes locales, restaura la sesión (token del backend o
 * sesión mock) y registra el manejo de sesión expirada. `BootGate` espera a que termine además
 * del tiempo mínimo del loader.
 */
export async function initializeApp(): Promise<void> {
  useSettingsStore.getState().hydrate()
  window.addEventListener(SESSION_EXPIRED_EVENT, () => {
    useDataStore.getState().clear()
    useAuthStore.setState({ user: null })
  })
  // Precarga los módulos de las pantallas de entrada mientras se muestra el loader,
  // para que la transición hacia el login o el panel no tenga esperas.
  void import('@/features/auth/LoginPage')
  void import('@/features/dashboard/DashboardPage')
  void import('@/features/movimientos/MovementFormModal')
  // Con backend real (p. ej. Render en plan gratuito, que se duerme por inactividad) se comprueba
  // el health check al entrar; mientras responde, el loader permanece visible.
  await warmUpBackend()
  await useAuthStore.getState().restore()
}
