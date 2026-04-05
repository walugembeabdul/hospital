<template>
  <div class="mx-auto flex h-16 items-center justify-between px-6 bg-white shadow-md">
    <!-- Logo -->
    <div class="flex items-center gap-3">
      <RouterLink class="text-teal-600 font-bold text-lg" :to="homeRoutes">MyApp</RouterLink>
    </div>

    <!-- Navigation (optional) -->
    <nav class="hidden md:flex items-center gap-6 text-sm">
      <RouterLink class="text-gray-500 hover:text-gray-700" to="/">Home</RouterLink>
      <RouterLink class="text-gray-500 hover:text-gray-700" to="/about">About</RouterLink>
      <RouterLink class="text-gray-500 hover:text-gray-700" to="/services">Services</RouterLink>
      <RouterLink class="text-gray-500 hover:text-gray-700" to="/contact">Contact</RouterLink>
    </nav>

    <!-- Logged-in User / Auth Section -->
    <div class="flex items-center gap-4">
      <!-- If user not logged in -->
      <div v-if="!myUser.is_logged_in">
        <RouterLink
          class="rounded-md bg-teal-600 px-4 py-2 text-sm text-white font-semibold hover:bg-teal-700"
          to="/login"
        >
          Login
        </RouterLink>
        <RouterLink
          class="hidden sm:inline-block rounded-md bg-gray-100 px-4 py-2 text-sm font-semibold text-teal-600 hover:bg-gray-200"
          to="/register"
        >
          Register
        </RouterLink>
      </div>

      <!-- If user logged in -->
      <div v-else class="flex items-center gap-4">
        <!-- User info -->
        <div class="flex items-center gap-2 bg-gray-100 px-3 py-2 rounded-lg shadow-sm">
          <span class="font-semibold text-gray-700">{{ myUser.authUser?.name }}</span>
          <span class="text-xs text-gray-500 bg-teal-200 px-2 py-0.5 rounded-full">
            {{ myUser.authUser?.role_name }}
          </span>
        </div>

        <!-- Logout button -->
        <button
          class="rounded-md bg-red-600 px-4 py-2 text-sm text-white font-semibold hover:bg-red-700 transition"
          @click="logoutUser"
        >
          Logout
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import UseUserStore from '@/stores/user'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue3-toastify'

const myUser = UseUserStore()
const router = useRouter()

function logoutUser() {
  myUser.SignOutUser()
  router.push("/login")
  toast.success("You are logged out")
}
//redirect
const homeRoutes=computed(()=>{
  if(!myUser.is_logged_in)return "/"
  switch(myUser.hasAnyRole){
    case "admin":
      return {name:'admin'}
      case "super_admin":
        return {name:'super_admin'}
        case "coach":
          return {name:"Coach"}
          case "player":
            return {name:"player"}
            case "fan":
              return {name:"fan"}
        default :
        return {name:"home"}
  }
})
</script>

<style scoped>
/* Smooth hover transitions */
button, .rounded-md {
  transition: all 0.2s ease-in-out;
}
</style>