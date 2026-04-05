<template>
  <CustomLayout>
    <div class="max-w-lg mx-auto mt-12 bg-white shadow-lg rounded-xl p-6">
    <h2 class="text-2xl font-bold mb-6 text-gray-800">Create Patient</h2>

    <form @submit.prevent="submitPatient" class="space-y-4">

      <!-- Name -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Full Name</label>
        <input
          v-model="form.name"
          name="name"
          type="text"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="Enter full name"
          required
        />
      </div>

      <!-- Email -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Email</label>
        <input
          v-model="form.email"
          type="email"
          name="email"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="Enter email"
        />
      </div>

      <!-- Phone -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Phone</label>
        <input
          v-model="form.phone"
          type="tel"
          name="phone"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="Enter phone number"
        />
      </div>

      <!-- Next of Kin -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Next of Kin</label>
        <input
          v-model="form.nok"
          name="nok"
          type="text"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="Enter next of kin name"
        />
      </div>

      <!-- Status -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Status</label>
        <select
          v-model="form.status"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          required
        >
          <option :value="null">--Select Status--</option>
          <option v-for="status in myStatuses.patientStatuses" :key="status" :value="status">
            {{ status }}
          </option>
        </select>
      </div>

      <!-- Department -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Department</label>
        <select
          v-model="form.department_id"
          name="department_id"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          required
        >
          <option :value="null">--Select Department--</option>
          <option v-for="dept in myDepartments.departments" :key="dept.id" :value="Number(dept.id)">
            {{ dept.name }}
          </option>
        </select>
      </div>

      <!-- Submit -->
      <div>
        <button
          type="submit"
          class="w-full bg-green-600 text-white py-2 rounded-xl hover:bg-green-700 transition"
        >
          {{ loading ? "Creating..." : "Create Patient" }}
        </button>
      </div>

    </form>
  </div>
  </CustomLayout>
</template>

<script setup>
import { ref, onMounted } from "vue";
import { toast } from "vue3-toastify";

import CustomLayout from "@/Layouts/CustomLayout.vue";
import UseDepartmentStore from "@/stores/department";
import UsePatientStore from "@/stores/patient";
import USeStatusStore from "@/stores/statuses";

const loading = ref(false);

const form = ref({
  name: "",
  email: "",
  phone: "",
  status: "",
  nok: "",
  department_id: "",

});

const myDepartments=UseDepartmentStore()
const myPatients=UsePatientStore()
const myStatuses=USeStatusStore()
onMounted(async () => {
 
  // Load departments from API
  try {
    await myDepartments.AllDepartments()
    await myStatuses.GetAllPatientsStatuses()
  } catch (err) {
    toast.error("Failed to load departments");
  }
});

const submitPatient = async () => {
  loading.value = true;
  try {
    const payload = {
      ...form.value,
      department_id:Number(form.value.department_id)
    };
   await myPatients.AddNewPatient(payload)
    // Reset form
    form.value = {
      name: "",
      email: "",
      phone: "",
      status: "",
      nok: "",
      department_id: "",
    
    };
  } catch (err) {
    toast.error(err.response?.data?.message || "Failed to create patient");
  } finally {
    loading.value = false;
  }
};
</script>