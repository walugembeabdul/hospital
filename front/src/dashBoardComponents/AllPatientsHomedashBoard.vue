<template>
  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
    
    <div
      v-for="patient in myPatients.patients"
      :key="patient.id"
      class="bg-white border rounded-2xl shadow-sm hover:shadow-md transition p-5"
    >
      <!-- Header -->
      <div class="flex items-center justify-between mb-3">
        <h2 class="text-lg font-semibold text-gray-800">
          {{ patient.name }}
        </h2>

        <span
          class="px-3 py-1 text-xs rounded-full font-medium"
          :class="patient.status === 'active'
            ? 'bg-green-100 text-green-700'
            : 'bg-red-100 text-red-600'"
        >
          {{ patient.status }}
        </span>
      </div>

      <!-- Contact -->
      <div class="space-y-1 text-sm text-gray-600">
        <p><span class="font-medium text-gray-700">Email:</span> {{ patient.email }}</p>
        <p><span class="font-medium text-gray-700">Phone:</span> {{ patient.phone }}</p>
        <p><span class="font-medium text-gray-700">Next of Kin:</span> {{ patient.nok }}</p>
      </div>

      <!-- Meta -->
      <div class="mt-4 pt-4 border-t text-xs text-gray-500 space-y-1">
        <p><span class="font-medium">Department:</span> {{ patient.department }}</p>
        <p><span class="font-medium">Created By:</span> {{ patient.creator }}</p>
        <p><span class="font-medium">ID:</span> #{{ patient.id }}</p>
      </div>

      <!-- Actions -->
      <div class="mt-4 flex gap-2">
        <RouterLink :to="{name:'patient_details',params:{id:patient.id}}">
        <button class="flex-1 bg-blue-600 text-white text-sm py-2 rounded-lg hover:bg-blue-700">
          View
        </button>
        </RouterLink>
        <button class="flex-1 bg-gray-100 text-gray-700 text-sm py-2 rounded-lg hover:bg-gray-200">
          Edit
        </button>
      </div>
    </div>

  </div>
</template>

<script setup>
import UsePatientStore from '@/stores/patient';
import { onMounted } from 'vue';


const myPatients=UsePatientStore()
onMounted(async()=>{
    await myPatients.GetAllPatients()
})
</script>