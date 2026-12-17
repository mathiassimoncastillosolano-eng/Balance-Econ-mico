import { create } from 'zustand'
import { services, USE_API } from '@/services'
import { pullSettings, pushSettings } from '@/services/http/httpSettings'
import { tokenStore } from '@/services/http/client'
import type { Settings } from '@/types/domain'

interface SettingsState {
  settings: Settings
  hydrate: () => void
  /** Con API: trae los ajustes guardados en la cuenta (best effort). */
  pull: () => Promise<void>
  update: (patch: Partial<Settings>) => void
}

export const useSettingsStore = create<SettingsState>((set, get) => ({
  settings: services.settings.load(),
  hydrate: () => set({ settings: services.settings.load() }),
  pull: async () => {
    if (!USE_API || !tokenStore.get()) return
    try {
      const remote = await pullSettings()
      services.settings.save(remote)
      set({ settings: remote })
    } catch { /* se mantienen los ajustes locales */ }
  },
  update: (patch) => {
    const next = { ...get().settings, ...patch }
    services.settings.save(next)
    set({ settings: next })
    if (USE_API && tokenStore.get()) void pushSettings(next).catch(() => undefined)
  },
}))
