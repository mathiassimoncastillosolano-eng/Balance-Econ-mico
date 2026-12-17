import type { Budget, Category, Concept, Transaction, UserData } from '@/types/domain'
import type { BudgetService, CategoryService, DataService, TransactionService } from '../types'
import { request, requestText } from './client'

// La identidad del usuario viaja en el token; el parámetro userId de las interfaces se ignora.

export const httpCategoryService: CategoryService = {
  createCategory: (_u, input) => request<Category>('POST', '/categories', input),
  updateCategory: (_u, id, input) => request<Category>('PATCH', `/categories/${id}`, input),
  deleteCategory: (_u, id, strategy) => request<void>('DELETE', `/categories/${id}`, strategy),
  createConcept: (_u, input) => request<Concept>('POST', '/concepts', input),
  updateConcept: (_u, id, input) => request<Concept>('PATCH', `/concepts/${id}`, input),
  deleteConcept: (_u, id) => request<void>('DELETE', `/concepts/${id}`),
}

export const httpTransactionService: TransactionService = {
  create: (_u, input) => request<Transaction>('POST', '/transactions', input),
  update: (_u, id, input) => request<Transaction>('PUT', `/transactions/${id}`, input),
  remove: (_u, id) => request<void>('DELETE', `/transactions/${id}`),
  restore: (_u, id) => request<void>('POST', `/transactions/${id}/restore`),
}

export const httpBudgetService: BudgetService = {
  create: (_u, input) => request<Budget>('POST', '/budgets', input),
  update: (_u, id, input) => request<Budget>('PATCH', `/budgets/${id}`, input),
  remove: (_u, id) => request<void>('DELETE', `/budgets/${id}`),
}

export const httpDataService: DataService = {
  load: () => request<UserData>('GET', '/data'),
  resetDemo: () => request<void>('POST', '/data/reset-demo'),
  clearMovements: () => request<void>('POST', '/data/clear-movements'),
  exportJSON: () => requestText('GET', '/data/export'),
}
