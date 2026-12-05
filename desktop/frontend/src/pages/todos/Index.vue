<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useTodoStore } from '../../stores/todoStore'
import { onMounted } from 'vue' 

const todoStore = useTodoStore()
const { todos, loading, error, pagination } = storeToRefs(todoStore)

const deleteTodo = async (id: number) => {
  try {
    await todoStore.deleteTodo(id)
  } catch {
    // Error is already stored in Pinia.
  }
}

onMounted(async () => {
  try {
    await todoStore.fetchTodos({
      page: 1,
      per_page: 10,
    })
  } catch {
    // Error is already stored in Pinia.
  }
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold">Todos</h1>

        <p class="text-base-content/60">
          Manage your daily tasks.
        </p>
      </div>

      <RouterLink
        :to="{ name: 'todos.create' }"
        class="btn btn-primary"
      >
        + Create Todo
      </RouterLink>
    </div>

    <div class="card bg-base-100 shadow-sm">
      <div class="card-body">
        <div class="overflow-x-auto">
          <table class="table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Title</th>
                <th>Description</th>
                <th>Status</th>
                <th>Actions</th>
              </tr>
            </thead>

            <tbody>
              <tr v-if="loading">
                <td colspan="5" class="text-center py-10">
                  <span class="loading loading-spinner"></span>
                </td>
              </tr>

              <tr v-else-if="error">
                <td colspan="5" class="text-center text-error">
                  {{ error }}
                </td>
              </tr>

              <tr v-else-if="!todos.length">
                <td colspan="5" class="text-center py-10">
                  No todos found.
                </td>
              </tr>

              <template v-else>
                <tr v-for="todo in todos" :key="todo.id">
                  <td>{{ todo.id }}</td>
                  <td>{{ todo.title }}</td>
                  <td>{{ todo.description }}</td>
                  <td>
                    <span
                      class="badge"
                      :class="todo.completed
                        ? 'badge-success'
                        : 'badge-warning'"
                    >
                      {{ todo.completed ? 'Completed' : 'Pending' }}
                    </span>
                  </td>
                  <td class="space-x-2">
                    <button class="btn btn-sm">Edit</button>
                    <button
                      class="btn btn-sm btn-error"
                      @click="deleteTodo(todo.id)"
                    >
                      Delete
                    </button>
                  </td>
                </tr>
              </template>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>