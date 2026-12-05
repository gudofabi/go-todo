<script setup lang="ts">
import { reactive } from 'vue'
import { useTodoStore } from '../stores/todoStore'
import { useRouter } from 'vue-router'
const todoStore = useTodoStore()
const router = useRouter()

interface TodoForm {
  title: string
  description: string
  completed: boolean
}

const form = reactive<TodoForm>({
  title: '',
  description: '',
  completed: false,
})

const reset = () => {
  form.title = ''
  form.description = ''
  form.completed = false
}

const submit = () => {
    todoStore.createTodo({ ...form })
    reset()
    router.push({ name: 'todos.index' })
}
</script>

<template>
  <div class="card bg-base-100 shadow-sm w-full max-w-lg">
    <div class="card-body">
      <h2 class="card-title text-xl">Create Todo</h2>

      <p class="text-base-content/60">
        Add a new task to your todo list.
      </p>

      <form class="space-y-4 mt-4" @submit.prevent="submit">
        <!-- Title -->
        <fieldset class="fieldset">
          <legend class="fieldset-legend">
            Title *
          </legend>

          <input
            v-model="form.title"
            type="text"
            class="input w-full"
            placeholder="Enter task title"
            required
          />
        </fieldset>

        <!-- Description -->
        <fieldset class="fieldset">
          <legend class="fieldset-legend">
            Description
          </legend>

          <textarea
            v-model="form.description"
            class="textarea w-full"
            placeholder="Enter task description"
            rows="4"
          />
        </fieldset>

        <!-- Completed -->
        <label class="label">
          <input
            v-model="form.completed"
            type="checkbox"
            class="checkbox checkbox-primary"
          />
          Mark as completed
        </label>

        <div class="divider"></div>

        <!-- Actions -->
        <div class="flex justify-end gap-2">
          <button
            type="button"
            class="btn btn-ghost"
            @click="reset"
          >
            Reset
          </button>

          <button
            type="submit"
            class="btn btn-primary"
            :disabled="!form.title.trim()"
          >
            Create Todo
          </button>
        </div>
      </form>
    </div>
  </div>
</template>