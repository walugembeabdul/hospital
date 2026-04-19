<template>
  <CustomLayout>
    <div class="max-w-6xl mx-auto mt-10 p-6 bg-white shadow-lg rounded-xl">
    <h2 class="text-2xl font-bold mb-6 text-gray-800">Patients List</h2>

    <div class="overflow-x-auto" v-if="myPatients.patients.length">
      <table class="min-w-full table-auto border border-gray-200 rounded-lg">
        <thead class="bg-gray-100">
          <tr>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">ID</th>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">Name</th>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">Email</th>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">Phone</th>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">Next of Kin</th>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">Status</th>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">Creator</th>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">Department</th>
            <th class="px-4 py-2 text-left text-sm font-medium text-gray-700">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="patient in myPatients.patients"
            :key="patient.ID"
            class="border-t border-gray-200 hover:bg-gray-50"
          >
            <td class="px-4 py-2 text-sm text-gray-700">{{ patient.id }}</td>
            <td class="px-4 py-2 text-sm text-gray-700">{{ patient.name }}</td>
            <td class="px-4 py-2 text-sm text-gray-700">{{ patient.email }}</td>
            <td class="px-4 py-2 text-sm text-gray-700">{{ patient.phone }}</td>
            <td class="px-4 py-2 text-sm text-gray-700">{{ patient.nextOfKin }}</td>
            <td class="px-4 py-2 text-sm text-gray-700">{{ patient.status }}</td>
            <td class="px-4 py-2 text-sm text-gray-700">{{ patient.creator }}</td>
            <td class="px-4 py-2 text-sm text-gray-700">{{ patient.department }}</td>
            <td class="px-4 py-2 text-sm text-gray-700">
              <RouterLink to="/add/patient_visit">
              <button class="bg-blue-500 text-white py-1 px-3 rounded-lg hover:bg-blue-600 transition">
                Add Visit
              </button>
            </RouterLink>
            </td>
          </tr>
          
        </tbody>
      </table>
      <div>
       
      </div>
    </div>
    <div v-else>
<p class="px-4 py-2 text-center text-gray-500">
    No patients found.
</p>
    </div>
  </div>
  </CustomLayout>
</template>

<script setup>
import { ref, onMounted } from "vue";
import CustomLayout from "@/Layouts/CustomLayout.vue";
import UsePatientStore from "@/stores/patient";

const myPatients = UsePatientStore()

onMounted(async () => {
  
   await myPatients.GetAllPatients()
  
});
</script>