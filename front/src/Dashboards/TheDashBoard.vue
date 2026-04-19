<template>
  <CustomLayout>
    <div class="p-6 bg-gray-50 min-h-screen">
      <h1 class="text-2xl font-bold text-gray-800 mb-6">
        {{ dashboardTitle }} Dashboard
      </h1>

      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div
          v-for="(card, index) in dashboardCards"
          :key="index"
          class="bg-white rounded-2xl shadow-sm border border-gray-100 p-5"
        >
          <p class="text-sm text-gray-500">{{ card.label }}</p>
          <h2 class="text-2xl font-bold text-gray-800 mt-2">{{ card.value }}</h2>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
        <h2 class="text-lg font-semibold text-gray-800 mb-4">
          Quick Actions
        </h2>

       <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
  <RouterLink
    v-for="(action, index) in quickActions"
    :key="index"
    :to="action.route"
    class="bg-blue-600 hover:bg-blue-700 text-white rounded-xl py-3 px-4 font-medium transition text-center"
  >
    {{ action.label }}
  </RouterLink>
</div>
      </div>
    </div>
  </CustomLayout>
</template>

<script setup>
import { computed, onMounted } from "vue";
import CustomLayout from "@/Layouts/CustomLayout.vue";
import UseUserStore from "@/stores/user";
import { RouterLink } from "vue-router";
import UseDashBoardStatsStore from "@/stores/mydashboardStats";

const myDashBoard=UseDashBoardStatsStore()
const authStore = UseUserStore();

onMounted(async()=>{
  await myDashBoard.fetchStats()
  if (!authStore.initialized){
   authStore.init()
}
})

const role = computed(() =>{

return  authStore.authUser?.role_name || "user"
});

const dashboardConfig = {
  super_admin: {
    title: "Super Admin",
    cards: [
      { label: "Total Users", value: myDashBoard.stats.total_users },
      { label: "Total Patients", value: myDashBoard.stats.total_patients },
      { label: "Total Doctors", value: myDashBoard.stats.total_doctors },
      { label: "Departments", value: myDashBoard.stats.total_departments },
    ],
    actions: [
      {label: "Create User",route:"/add/user"},
      {label:"Assign Role",route:"/add/role"},
      {label:"Add Department",route:"/add/department"}
    ],
  },

  admin: {
    title: "Admin",
    cards: [
      { label: "Today's Patients", value: myDashBoard.stats.total_todays_visits },
      { label: "Total Prescriptions", value: myDashBoard.stats.total_prescriptions },
      { label: "Active Staff", value: myDashBoard.stats.total_users },
      { label: "Pending Prescriptions", value: myDashBoard.stats.total_pending_prescriptions },
    ],
    actions: [
      {label: "Register Staff", route: "/add/user"},
      {label: "Manage Departments", route: "/add/departments"},
     // {label: "View Reports", route: "/view/reports"}
    ],
  },

  doctor: {
    title: "Doctor",
    cards: [
      { label: "Patients Waiting", value: 18 },
      { label: "Consultations Today", value: myDashBoard.stats.today_consultations },
      { label: "Pending Lab Results", value: 7 },
      { label: "Pending Prescriptions", value: myDashBoard.stats.total_pending_prescriptions },
    ],
    actions: [
      {label: "Start Consultation", route: "/start/consultation"},
      {label: "Request Lab Test", route: "/request/lab/test"},
      {label: "Create Prescription", route: "/create/prescription"}
    ],
  },

  nurse: {
    title: "Nurse",
    cards: [
      { label: "Patients Waiting", value: 20 },
      { label: "Vitals Pending", value: 11 },
      { label: "Assigned Patients", value: 15 },
      { label: "Today's Visits", value: 32 },
    ],
    actions: [
      {label: "Record Vitals", route: "/record/vitals"},
      {label: "Admit Patient", route: "/admit/patient"},
      {label: "Update Status", route: "/update/status"}
    ],
  },

  pharmacist: {
    title: "Pharmacist",
    cards: [
      { label: "Pending Prescriptions", value: 14 },
      { label: "Low Stock", value: 6 },
      { label: "Expiring Drugs", value: 4 },
      { label: "Dispensed Today", value: 28 },
    ],
    actions: [
      {label: "Dispense Drugs", route: "/dispense/drugs"},
      {label: "Update Stock", route: "/update/stock"},
      {label: "Add Product", route: "/add/product"}
    ],
  },

  dispenser: {
    title: "Dispenser",
    cards: [
      { label: "To Dispense", value: 16 },
      { label: "Completed Today", value: 22 },
      { label: "Pending Clarifications", value: 3 },
      { label: "Refill Requests", value: 5 },
    ],
    actions: [
      {label: "Dispense Prescription", route: "/dispense/prescription"},
      {label: "Confirm Delivery", route: "/confirm/delivery"}
    ],
  },

  cashier: {
    title: "Cashier",
    cards: [
      { label: "Pending Invoices", value: 19 },
      { label: "Paid Today", value: 41 },
      { label: "Revenue Today", value: "UGX 2.4M" },
      { label: "Unpaid Bills", value: 8 },
    ],
    actions: [
      {label: "Create Invoice", route: "/create/invoice"},
      {label: "Receive Payment", route: "/receive/payment"},
      {label: "Print Receipt", route: "/print/receipt"}
    ],
  },

  lab_technologist: {
    title: "Lab Technologist",
    cards: [
      { label: "Pending Requests", value: 13 },
      { label: "Completed Tests", value: 29 },
      { label: "Urgent Samples", value: 4 },
      { label: "Reports Pending", value: 6 },
    ],
    actions: [
      {label: "Record Results", route: "/record/results"},
      {label: "View Requests", route: "/view/requests"},
      {label: "Mark Completed", route: "/mark/completed"}
    ],
  },

  user: {
    title: "User",
    cards: [
      { label: "Notifications", value: 3 },
      { label: "Assigned Tasks", value: 5 },
      { label: "Profile Status", value: "Active" },
      { label: "Messages", value: 2 },
    ],
    actions: [
      {label: "View Profile", route: "/view/profile"},
      {label: "Check Tasks", route: "/check/tasks"}
    ],
  },
};

const currentDashboard = computed(() => {
  return dashboardConfig[role.value] || dashboardConfig.user;
});

const dashboardTitle = computed(() => currentDashboard.value.title);
const dashboardCards = computed(() => currentDashboard.value.cards);
const quickActions = computed(() => currentDashboard.value.actions);
</script>
