import { APP_CONFIG } from '@/app/config'
import { USE_API } from '@/services'

/** true si hay Client ID y backend: sin ambos el botón no tiene a quién entregar el token. */
export const GOOGLE_ENABLED = APP_CONFIG.googleClientId !== '' && USE_API
