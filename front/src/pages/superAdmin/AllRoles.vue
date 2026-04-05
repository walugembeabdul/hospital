<template>
  <CustomLayout>
    <div class="max-w-4xl mx-auto mt-10 bg-white shadow-lg rounded-2xl p-6">
      <h2 class="text-2xl font-bold mb-6 text-gray-800">Roles</h2>

      <div v-if="loading && myRole.roles?.length" class="text-center py-10">
        Loading roles...
      </div>

      <table v-else class="w-full table-auto border-collapse border border-gray-200">
        <thead>
          <tr class="bg-gray-100">
            <th class="border px-4 py-2 text-left">ID</th>
            <th class="border px-4 py-2 text-left">Name</th>
            <th class="border px-4 py-2 text-left">Creator</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="role in myRole.roles" :key="role.ID" class="hover:bg-gray-50">
            <td class="border px-4 py-2">{{ role.id }}</td>
            <td class="border px-4 py-2">{{ role.name }}</td>
            <td class="border px-4 py-2">{{ role.creator }}</td>
          </tr>
        </tbody>
      </table>

      <div v-if="myRole.roles.length === 0 && !loading" class="text-gray-500 mt-4 text-center">
        No roles found.
      </div>
    </div>
  </CustomLayout>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import CustomLayout from '@/Layouts/CustomLayout.vue';
import UseRoleStore from '@/stores/roles';
import { toast } from 'vue3-toastify';

const myRole = UseRoleStore();
const loading = ref(false);



onMounted(async() => {
  loading.value=true
  try {
    await myRole.AllRoles()
  } catch (error) {
    toast.error("failed to fetch roles")
  }finally{
    loading.value=false
  }
});
</script>

<style scoped>
table th {
  background-color: #f3f4f6;
}
</style>