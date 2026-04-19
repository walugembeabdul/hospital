<template>
    <CustomLayout>
  <div class="max-w-xl mx-auto bg-white shadow-xl rounded-2xl p-6">
    <h2 class="text-2xl font-bold mb-6 text-gray-800">
      Create Patient Visit
    </h2>

```
<form @submit.prevent="submitVisit" class="space-y-5">

  <!-- Patient Select -->
  <div>
    <label class="block text-sm font-medium text-gray-600 mb-1">
      Select Patient
    </label>
    <select
      v-model="form.patient_id"
      class="w-full border rounded-lg px-3 py-2 focus:ring-2 focus:ring-blue-500"
      required
    >
      <option disabled value="">-- Choose Patient --</option>
      <option v-for="patient in myPatients.patients" :key="patient.id" :value="patient.id">
        {{ patient.name }}
      </option>
    </select>
  </div>

  <!-- Date -->
  <div>
    <label class="block text-sm font-medium text-gray-600 mb-1">
      Visit Date
    </label>
    <input
      type="datetime-local"
      v-model="form.date"
      class="w-full border rounded-lg px-3 py-2 focus:ring-2 focus:ring-blue-500"
      required
    />
  </div>

  <!-- Submit -->
  <button
    type="submit"
    class="w-full bg-blue-600 text-white py-2 rounded-lg hover:bg-blue-700 transition"
  >
    {{loading? "Creating Visit" : "Create Visit"}}
  </button>

</form>


  </div>
  </CustomLayout>
</template>

<script setup>
import CustomLayout from "@/Layouts/CustomLayout.vue"
import UsePatientStore from "@/stores/patient"
import useVisitsStore from "@/stores/visits"
import { ref, onMounted } from "vue"

const loading=ref(false)
const form = ref({
  patient_id: null,
  date: ""
})
const myPatients=UsePatientStore()
const myVisit=useVisitsStore()

onMounted(async()=>{
    await myPatients.GetAllPatients()
})
//submit visit
async function submitVisit() {
  const formdate=new Date(form.value.date).toISOString()
  
  try {
    loading.value=true
     console.log("patient_id submitted",form.value.patient_id)
    await myVisit.AddNewVisit({
      ...form.value,
     date: formdate
    
    })
   
    form.value={
      patient_id:null,
      date:""
    }
  } catch (error) {
    
  }finally{
    loading.value=false
  }
}
</script>