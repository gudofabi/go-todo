export interface Todo {
  id: number
  title: string
  description: string | null
  completed: boolean
  created_at: string
  updated_at: string
}

export interface TodoPayload {
  title: string
  description: string | null
  completed?: boolean
}

export interface TodoFilter {
  page?: number
  per_page?: number
  search?: string
  completed?: boolean
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}