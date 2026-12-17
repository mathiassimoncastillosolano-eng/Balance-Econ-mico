import type { User } from '@/types/domain'
import type { AuthService } from '../types'
import { request, tokenStore } from './client'

interface Session { token: string; user: User }

export const httpAuthService: AuthService = {
  async restoreSession() {
    if (!tokenStore.get()) return null
    try {
      return (await request<{ user: User }>('GET', '/auth/me')).user
    } catch {
      tokenStore.clear()
      return null
    }
  },
  async login({ email, password, remember }) {
    const s = await request<Session>('POST', '/auth/login', { email, password, remember })
    tokenStore.set(s.token, remember)
    return s.user
  },
  async register({ name, email, password }) {
    const s = await request<Session>('POST', '/auth/register', { name, email, password })
    tokenStore.set(s.token, true)
    return s.user
  },
  async loginWithGoogle(credential, remember) {
    const s = await request<Session>('POST', '/auth/google', { credential, remember })
    tokenStore.set(s.token, remember)
    return s.user
  },
  async logout() {
    try { await request('POST', '/auth/logout') } catch { /* la sesión local se limpia igual */ }
    tokenStore.clear()
  },
  async requestPasswordReset(email) {
    const r = await request<{ code?: string }>('POST', '/auth/password/request', { email })
    return { code: r.code ?? '' }
  },
  async resetPassword({ email, code, password }) {
    await request('POST', '/auth/password/reset', { email, code, password })
  },
  async updateProfile(_userId, { name, email }) {
    return request<User>('PUT', '/auth/profile', { name, email })
  },
  async changePassword(_userId, current, next) {
    const s = await request<Session>('PUT', '/auth/password', { current, next })
    tokenStore.replace(s.token)
  },
}
