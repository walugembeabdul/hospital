<template>
  <CustomLayout>
    <div class="bg-white shadow-xl rounded-2xl p-6">

      <!-- Header -->
      <div class="flex justify-between items-center mb-6">
        <div>
          <h2 class="text-xl font-bold text-gray-800">Departments</h2>
          <p class="text-sm text-gray-500">Manage all departments</p>
        </div>

        <RouterLink
          to="/add/department"
          class="bg-green-600 text-white px-4 py-2 rounded-lg hover:bg-green-700"
        >
          + Add Department
        </RouterLink>
        <br>
        <button @click="back()" class="bg-gray-500 text-white px-4 py-2 rounded-lg hover:bg-gray-600">
          Back
        </button>
      </div>

      <!-- Table -->
      <div class="overflow-x-auto">
        <table class="min-w-full text-sm text-left">
          <thead class="bg-gray-100 text-gray-600">
            <tr>
              <th class="px-4 py-3">#</th>
              <th class="px-4 py-3">Name</th>
              <th class="px-4 py-3">Created By</th>
            </tr>
          </thead>

          <tbody v-if="myDepartments.departments.length">
            <tr
              v-for="(dept, index) in myDepartments.departments"
              :key="dept.id"
              class="border-b hover:bg-gray-50"
            >
              <td class="px-4 py-3">{{ index + 1 }}</td>
              <td class="px-4 py-3 font-medium text-gray-800">
                {{ dept.name }}
              </td>
              <td class="px-4 py-3 text-gray-600">
                {{ dept.creator }}
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Empty State -->
        <div v-if="myDepartments.departments.length === 0" class="text-center py-10 text-gray-400">
          No departments found
        </div>
      </div>

    </div>
  </CustomLayout>
</template>

<script setup>
import CustomLayout from '@/Layouts/CustomLayout.vue'
import UseDepartmentStore from '@/stores/department'
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
const myDepartments=UseDepartmentStore()
const router=useRouter()



onMounted(async()=>{
    await myDepartments.AllDepartments()
})
function back(){
    router.go(-1)
}

</script>