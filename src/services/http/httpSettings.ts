import type { Settings } from '@/types/domain'
import { request } from './client'

export const pullSettings = (): Promise<Settings> => request<Settings>('GET', '/settings')
export const pushSettings = (s: Settings): Promise<Settings> => request<Settings>('PUT', '/settings', s)
