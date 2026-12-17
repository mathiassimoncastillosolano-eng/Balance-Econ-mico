import { httpAuthService } from './http/httpAuthService'
import { httpBudgetService, httpCategoryService, httpDataService, httpTransactionService } from './http/httpDataServices'
import { API_URL } from './http/client'
import { mockAuthService } from './mock/mockAuthService'
import { mockBudgetService } from './mock/mockBudgetService'
import { mockCategoryService } from './mock/mockCategoryService'
import { mockDataService } from './mock/mockDataService'
import { mockSettingsService } from './mock/mockSettingsService'
import { mockTransactionService } from './mock/mockTransactionService'

/** true cuando `VITE_API_URL` apunta al backend; si está vacía la app funciona con datos mock locales. */
export const USE_API = API_URL !== ''

/**
 * Punto único de inyección de servicios.
 * Los ajustes visuales (tema, moneda…) siguen siendo locales en ambos modos.
 */
export const services = USE_API
  ? {
      auth: httpAuthService,
      data: httpDataService,
      categories: httpCategoryService,
      transactions: httpTransactionService,
      budgets: httpBudgetService,
      settings: mockSettingsService,
    }
  : {
      auth: mockAuthService,
      data: mockDataService,
      categories: mockCategoryService,
      transactions: mockTransactionService,
      budgets: mockBudgetService,
      settings: mockSettingsService,
    }

export { ServiceError } from './types'
export type * from './types'
