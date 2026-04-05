<template>
  <CustomLayout>
    <div class="max-w-3xl mx-auto bg-white shadow-xl rounded-2xl p-8 space-y-6">

      <!-- Header -->
      <div>
        <h2 class="text-2xl font-bold text-gray-800">Create Role</h2>
        <p class="text-sm text-gray-500">Add a new Role to the system</p>
      </div>

      <!-- Form -->
      <form @submit.prevent="submitForm" class="space-y-5">

        <!-- Department Name -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            role Name
          </label>
          <input
            v-model="form.name"
            type="text"
            name="name"
            placeholder="e.g  admin"
            class="w-full rounded-xl border border-gray-300 
            px-4 py-2 focus:ring-2 focus:ring-primary-600 focus:outline-none"
          />
          <p v-if="errors.name" class="text-red-500 text-sm mt-1">
            {{ errors.name }}
          </p>
        </div>

        <!-- Buttons -->
        <div class="flex justify-end gap-3">
          <RouterLink
            to="/roles"
            class="px-4 py-2 rounded-lg bg-gray-100 hover:bg-gray-200 text-sm"
          >
            Cancel
          </RouterLink>

          <button
            type="submit"
            class="px-6 py-2 rounded-lg bg-blue-600 text-white hover:bg-blue-700 transition"
          >
          {{loading? "Creating role...." : "Add role"}}
          </button>
        </div>

      </form>
    </div>
  </CustomLayout>
</template>

<script setup>


import CustomLayout from '@/Layouts/CustomLayout.vue'
import UseRoleStore from '@/stores/roles'
import { ref } from 'vue'

const myRoles=UseRoleStore()
const form = ref({
  name: ''
})
const loading=ref(false)
const errors = ref({})

const submitForm = async () => {
  console.log("submitting form",form.value)
  errors.value.name = ''
  

  try {
    loading.value=true
    await myRoles.AddNewRole(form.value)
form.value={name:""}
    // redirect
    
  } catch (err) {
    if (err.response?.data?.error) {
      errors.name = err.response.data.error
    }
  }finally{
    loading.value=false
  }
}
</script>