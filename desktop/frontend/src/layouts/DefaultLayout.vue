<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <div class="min-h-screen bg-base-200">
    <div class="navbar bg-base-100 shadow-sm px-6">
      <div class="flex-1">
        <RouterLink
          :to="{ name: 'todos.index' }"
          class="text-xl font-bold"
        >
          Go Todo
        </RouterLink>
      </div>

      <div class="flex gap-2">
        <RouterLink
          :to="{ name: 'todos.index' }"
          class="btn btn-ghost"
        >
          Todos
        </RouterLink>

        <RouterLink
          :to="{ name: 'todos.create' }"
          class="btn btn-primary"
        >
          Create Todo
        </RouterLink>
      </div>
    </div>

    <main class="p-6">
      <slot />
    </main>
  </div>
</template>