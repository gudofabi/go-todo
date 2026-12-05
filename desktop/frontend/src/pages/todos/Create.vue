<script setup lang="ts">
import { RouterLink } from 'vue-router'
import TodoForm from '../../components/TodoForm.vue'
</script>

<template>
  <div class="space-y-6">
    <div class="breadcrumbs text-sm">
      <ul>
        <li>
          <RouterLink :to="{ name: 'todos.index' }">
            Todos
          </RouterLink>
        </li>

        <li>Create</li>
      </ul>
    </div>

    <TodoForm />
  </div>
</template>