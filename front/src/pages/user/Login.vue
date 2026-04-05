<template>
  <div class="max-w-md mx-auto mt-20 bg-white shadow-lg rounded-xl p-6">
    <h2 class="text-2xl font-bold mb-6 text-gray-800">Login</h2>

    <form @submit.prevent="submitLogin" class="space-y-4">

      <!-- Email -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Email</label>
        <input
          v-model="form.email"
          type="email"
          name="email"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="Enter your email"
          required
        />
      </div>

      <!-- Password -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Password</label>
        <input
          v-model="form.password"
          type="password"
          name="password"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="Enter your password"
          required
        />
      </div>

      <!-- Submit -->
      <div>
        <button
          type="submit"
          class="w-full bg-blue-600 text-white py-2 rounded-xl hover:bg-blue-700 transition"
        >
          {{ loading ? "Logging in..." : "Login" }}
        </button>
      </div>

    </form>

    <p v-if="error" class="mt-4 text-red-500">{{ error }}</p>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import UseUserStore from '@/stores/user'
import { useRouter } from 'vue-router'

const myUser = UseUserStore()
const router=useRouter()
const loading = ref(false)
const error = ref('')

const form = ref({
  email: '',
  password: ''
})
const loggedInUser=computed(()=>{
  if(!myUser.authUser.role_name)return {name:"home"}
const role=myUser.authUser.role_name
if (role==="super_admin")return {name:"super_admin"}
if (role==="admin")return{name:"admin"}
return {name:"home"}
})
const submitLogin = async () => {
  loading.value = true
  error.value = ''

  try {
   await myUser.SignInUser(form.value)
   router.push({name:loggedInUser.value.name})
  } catch (err) {
    error.value = err.response?.data?.reason || 'Login failed'
  } finally {
    loading.value = false
  }
}
</script>