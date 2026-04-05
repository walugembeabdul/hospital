<template>
    <CustomLayout>
  <div class="p-6 max-w-6xl mx-auto">
    <h2 class="text-2xl font-bold mb-4">All Users</h2>

    <!-- Filters -->
    <div class="flex flex-wrap gap-4 mb-4">
      <!-- Status filter -->
      <select v-model="statusFilters" class="border rounded px-3 py-2">
        <option  :value="null">All Statuses</option>
        <option v-for="status in allStatuses" :value="status" :key="status">{{ status }}</option>
        
      </select>

      <!-- Search -->
      <input
        v-model="search"
        type="text"
        placeholder="Search by name or email"
        class="border rounded px-3 py-2 flex-1"
      />

      <button
      type="submit"
        @click="searchUsers"
        class="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700"
      >
       {{loading? "Search------":"search"}}
      </button>
    </div>

    <!-- Users table -->
    <div class="overflow-x-auto">
      <table class="min-w-full border">
        <thead class="bg-gray-100">
          <tr>
            <th class="text-left px-4 py-2 border">ID</th>
            <th class="text-left px-4 py-2 border">Name</th>
            <th class="text-left px-4 py-2 border">Email</th>
            <th class="text-left px-4 py-2 border">Department</th>
            <th class="text-left px-4 py-2 border">Role</th>
            <th class="text-left px-4 py-2 border">Status</th>
          </tr>
        </thead>
        <tbody v-if="myUsers.users.length">
          <tr :class="StatusColors(user.Status)"
           v-for="user in myUsers.users" :key="user.ID" class="hover:bg-gray-50">
            <td class="px-4 py-2 border">{{ user.id }}</td>
            <td class="px-4 py-2 border">{{ user.name }}</td>
            <td class="px-4 py-2 border">{{ user.email }}</td>
            <td class="px-4 py-2 border">{{ user.department_name }}</td>
            <td class="px-4 py-2 border">{{ user.role_name }}</td>
            <td class="px-4 py-2 border capitalize">{{ user.Status }}</td>
          </tr>
        </tbody>
       
      </table>
    </div>
  </div>
  </CustomLayout>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import CustomLayout from '@/Layouts/CustomLayout.vue'
import UseUserStore from '@/stores/user'
import { debounce } from 'lodash'
import USeStatusStore from '@/stores/statuses'
const allStatuses=["active","terminated","suspended"]
const myUsers = UseUserStore()
const myStatuses=USeStatusStore()
const StatusColors=(Status)=>{
switch(Status){
    case "active":
        return "text-green-600"
    case "terminated":
        return "text-red-600"
    case "suspended":
        return "text-yellow-600"
    default:
        return ""
}
}
const loading=ref(false)
//search users
const statusFilters=ref(null)
const search=ref("")
const searchUsers=debounce(async()=>{
    loading.value=true
   const query={
        name:search.value,
        email:search.value,
        status:statusFilters.value
        }
        
    try {
        if (!search.value && !statusFilters.value){
            await myUsers.GetAllUsers()
        } else {
            await myUsers.SearchUsers(query)
        }
        
    } catch (error) {
        
    }finally{
        loading.value=false
    }
},400)

// Initial fetch
onMounted(async() => {
  await myUsers.GetAllUsers()
  await myStatuses.GetAllStatuses()
})
</script>

<style scoped>
/* optional hover styling already included above */
</style>