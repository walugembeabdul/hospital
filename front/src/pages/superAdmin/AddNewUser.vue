<template>
 <CustomLayout>
     <div class="max-w-xl mx-auto mt-10 bg-white shadow-lg rounded-2xl p-6">
    <h2 class="text-2xl font-bold mb-6 text-gray-800">Create User</h2>

    <form @submit.prevent="submitForm" class="space-y-4">

      <!-- Name -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Name</label>
        <input
          v-model="form.name"
          name="name"
          type="text"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="Enter full name"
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

      <!-- Password -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Password</label>
        <input
          v-model="form.password"
          name="password"
          type="password"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="Enter password"
        />
      </div>
      <!-- confirm password -->
       <div>
        <label class="block text-sm font-medium text-gray-700">confirm_Password</label>
        <input
          v-model="form.confirm_password"
          type="password"
          name="confirm_password"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
          placeholder="please confirm password"
        />
      </div>
<div v-if="myUser.authUser">
      
      <div>
        <label class="block text-sm font-medium text-gray-700">Department</label>
        <select
          v-model="form.department_id"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
        >
          <option  :value="null">Select Department</option>
          <option v-for="dept in myDepartment.departments" :key="dept.id" :value="Number(dept.id)">
            {{ dept.name }}
          </option>
        </select>
      </div>

      
      <div>
        <label class="block text-sm font-medium text-gray-700">Role</label>
        <select
          v-model="form.role_id"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
        >
          <option  :value="null">...--Select Role--..</option>
          <option v-for="role in myRole.roles" :key="role.id" :value="Number(role.id)">
            {{ role.name }}
          </option>
        </select>
      </div>
</div>
      <!-- Status -->
      <div>
        <label class="block text-sm font-medium text-gray-700">Status</label>
        <select
          v-model="form.status"
          class="mt-1 w-full px-4 py-2 border rounded-xl focus:ring-2 focus:ring-blue-500"
        >
          <option :value="null">---select user status---</option>
          <option v-for="status in myStatuses.UserStatuses" :key="status" :value="status">{{status}}</option>
         
        </select>
      </div>

      <!-- Submit -->
      <div>
        <button
          type="submit"
          class="w-full bg-blue-600 text-white py-2 rounded-xl hover:bg-blue-700 transition"
        >
          {{ loading ? "Creating..." : "Create User" }}
        </button>
      </div>
<div>
  <p>Already have an account?</p>
  <RouterLink to="/login" class="text-blue-600 hover:underline">Login here</RouterLink>
</div>
    </form>
  </div>
 </CustomLayout>
</template>

<script setup>
import CustomLayout from '@/Layouts/CustomLayout.vue';
import UseDepartmentStore from '@/stores/department';
import UseRoleStore from '@/stores/roles';
import USeStatusStore from '@/stores/statuses';
import UseUserStore from '@/stores/user';
import { onMounted, ref } from 'vue';
import { RouterLink } from 'vue-router';
import { toast } from 'vue3-toastify';

const myRole=UseRoleStore()
const myDepartment=UseDepartmentStore()
const myStatuses=USeStatusStore()
const myUser=UseUserStore()
onMounted(async()=>{
  await myStatuses.GetAllStatuses()
  await myDepartment.AllDepartments()
  await myRole.AllRoles()
})
const loading=ref(false)
const form = ref({
  name: "",
  email: "",
  password: "",
  confirm_password:"",
   department_id: "",
   role_id:null,
  status: "",
});



const submitForm = async() => {
  try {
   // console.log("Submitting:", form.value);
  loading.value=true
  if (form.value.password != form.value.confirm_password){
    toast.info("The provided password fields don't match")
    loading.value=false
    return
  }
  if(! form.value.role_id || !form.value.department_id){
    toast.info("empty role or department id")
    loading.value=false
    return
  }
  form.value.role_id=Number(form.value.role_id)
  console.log("ROLE ID:", form.value.role_id, typeof form.value.role_id)
await myUser.RegisterNewUser(form.value)

  } catch (error) {

    
  }finally{
    loading.value=false
  }

 
};
</script>