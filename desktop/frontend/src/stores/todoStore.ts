import { defineStore } from 'pinia'
import { ref } from 'vue'

import type {
  Todo,
  TodoPayload,
  TodoFilter,
} from '../types/todo'

import type {
  PaginatedResponse,
} from '../types/pagination'

const API_URL = import.meta.env.DEV ? '/api' : import.meta.env.VITE_API_URL

export const useTodoStore = defineStore('todo', () => {
  // State
  const todos = ref<Todo[]>([])
  const todo = ref<Todo | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const pagination = ref({
    current_page: 1,
    per_page: 10,
    total: 0,
    last_page: 1,
  })

  // Actions
  async function fetchTodos(filter: TodoFilter = {}) {
    loading.value = true
    error.value = null

    try {
      const params = new URLSearchParams()

      Object.entries(filter).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          params.set(key, String(value))
        }
      })

      const response = await fetch(
        `${API_URL}/todos?${params.toString()}`
      )

      if (!response.ok) {
        throw new Error('Failed to fetch todos')
      }

      const result: PaginatedResponse<Todo> =
        await response.json()

      todos.value = result.data ?? []

      pagination.value = {
        current_page: result.current_page,
        per_page: result.per_page,
        total: result.total,
        last_page: result.last_page,
      }

      return result
    } catch (err) {
      error.value =
        err instanceof Error ? err.message : 'Unknown error'

      throw err
    } finally {
      loading.value = false
    }
  }

  async function createTodo(payload: TodoPayload) {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`${API_URL}/todos`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Accept: 'application/json',
        },
        body: JSON.stringify(payload),
      })

      if (!response.ok) {
        throw new Error('Failed to create todo')
      }

      return await response.json()
    } catch (err) {
      error.value =
        err instanceof Error ? err.message : 'Unknown error'

      throw err
    } finally {
      loading.value = false
    }
  }

  async function deleteTodo(id: number) {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`${API_URL}/todos/${id}`, {
        method: 'DELETE',
      })

      if (!response.ok) {
        throw new Error('Failed to delete todo')
      }

      // Remove the deleted todo from the list
      todos.value = todos.value.filter((todo) => todo.id !== id)
    } catch (err) {
      error.value =
        err instanceof Error ? err.message : 'Unknown error'

      throw err
    } finally {
      loading.value = false
    }
  }

  console.log('API URL:', API_URL)

  return {
    todos,
    todo,
    loading,
    error,
    pagination,

    fetchTodos,
    createTodo,
    deleteTodo,
  }
})
