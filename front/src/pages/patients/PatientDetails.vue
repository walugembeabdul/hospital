<template>
  <CustomLayout>
    <div class="max-w-7xl mx-auto p-6 space-y-6">

      <!-- PAGE HEADER -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
        <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">

          <div>
            <p class="text-sm text-gray-500 mb-1">
              Patient Management
            </p>

            <h1 class="text-3xl font-bold text-gray-800">
              {{ myPatient.patient.name }}
            </h1>

            <div class="flex flex-wrap gap-4 mt-3 text-sm text-gray-600">
              <p>
                Patient ID:
                <span class="font-semibold text-gray-800">
                  #{{ myPatient.patient.id }}
                </span>
              </p>

              <p>
                Department:
                <span class="font-semibold text-gray-800">
                  {{ myPatient.patient.department || "Not Assigned" }}
                </span>
              </p>
            </div>
          </div>

          <!-- STATUS -->
          <div>
            <span
              class="px-4 py-2 rounded-full text-sm font-semibold"
              :class="
                myPatient.patient.status === 'active'
                  ? 'bg-green-100 text-green-700'
                  : 'bg-red-100 text-red-600'
              "
            >
              {{ myPatient.patient.status || "Unknown" }}
            </span>
          </div>
        </div>
      </div>

      <!-- MAIN GRID -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">

        <!-- LEFT SIDE -->
        <div class="lg:col-span-2 space-y-6">

          <!-- CONTACT INFORMATION -->
          <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
            <h2 class="text-lg font-semibold text-gray-800 mb-4">
              Contact Information
            </h2>

            <div class="grid md:grid-cols-2 gap-4">

              <div>
                <p class="text-sm text-gray-500">Email</p>
                <p class="font-medium text-gray-800">
                  {{ myPatient.patient.email || "Not Provided" }}
                </p>
              </div>

              <div>
                <p class="text-sm text-gray-500">Phone Number</p>
                <p class="font-medium text-gray-800">
                  {{ myPatient.patient.phone || "Not Provided" }}
                </p>
              </div>

              <div>
                <p class="text-sm text-gray-500">Next of Kin</p>
                <p class="font-medium text-gray-800">
                  {{ myPatient.patient.nok || "Not Provided" }}
                </p>
              </div>

              <div>
                <p class="text-sm text-gray-500">Created By</p>
                <p class="font-medium text-gray-800">
                  {{ myPatient.patient.creator || "System" }}
                </p>
              </div>

            </div>
          </div>

          <!-- VISIT HISTORY -->
          <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
            <h2 class="text-lg font-semibold text-gray-800 mb-4">
              Patient Visit History
            </h2>

            <div v-if="myVisit.Visits.length" class="space-y-4">

              <div
                v-for="visit in myVisit.Visits"
                :key="visit.id"
                class="border border-gray-100 rounded-xl p-4 hover:bg-gray-50 transition"
              >
                <div class="flex flex-col md:flex-row md:justify-between gap-2">

                  <div>
                    <p class="text-sm text-gray-500">
                      Visit Date
                    </p>
                    <p class="font-medium text-gray-800">
                      {{ new Date(visit.Date).toLocaleDateString() }}
                    </p>
                  </div>

                  <div>
                    <p class="text-sm text-gray-500">
                      Recorded By
                    </p>
                    <p class="font-medium text-gray-800">
                      {{ visit.Creator || "Unknown" }}
                    </p>
                  </div>

                </div>
              </div>

            </div>

            <div
              v-else
              class="text-center py-10 text-gray-500"
            >
              No patient visitation records found
            </div>
          </div>

        </div>

        <!-- RIGHT SIDE -->
        <div class="space-y-6">

          <!-- CLINICAL INFO -->
          <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
            <h2 class="text-lg font-semibold text-gray-800 mb-4">
              Clinical Information
            </h2>

            <div class="space-y-4">

              <div>
                <p class="text-sm text-gray-500">Department</p>
                <p class="font-medium text-gray-800">
                  {{ myPatient.patient.department || "Not Assigned" }}
                </p>
              </div>

              <div>
                <p class="text-sm text-gray-500">Status</p>
                <p class="font-medium text-gray-800">
                  {{ myPatient.patient.status || "Unknown" }}
                </p>
              </div>

              <div>
                <p class="text-sm text-gray-500">Patient ID</p>
                <p class="font-medium text-gray-800">
                  #{{ myPatient.patient.id }}
                </p>
              </div>

            </div>
          </div>

          <!-- ACTIONS -->
          <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
            <h2 class="text-lg font-semibold text-gray-800 mb-4">
              Quick Actions
            </h2>

            <div class="space-y-3">

              <button
                class="w-full bg-blue-600 hover:bg-blue-700 text-white font-medium py-3 rounded-xl transition"
              >
                Add Visit
              </button>

              <button
                class="w-full bg-gray-100 hover:bg-gray-200 text-gray-700 font-medium py-3 rounded-xl transition"
              >
                Edit Patient
              </button>

              <button
                class="w-full bg-red-50 hover:bg-red-100 text-red-600 font-medium py-3 rounded-xl transition"
              >
                Archive Patient
              </button>

            </div>
          </div>

        </div>

      </div>
    </div>
  </CustomLayout>
</template>

<script setup>
import CustomLayout from "@/Layouts/CustomLayout.vue";
import UsePatientStore from "@/stores/patient";
import useVisitsStore from "@/stores/visits";
import { onMounted } from "vue";
import { useRoute } from "vue-router";

const route = useRoute();
const id = route.params.id;

const myPatient = UsePatientStore();
const myVisit = useVisitsStore();

onMounted(async () => {
  await myPatient.GetPatientDetails(id);
  await myVisit.GetVisitInfo(id);
});
</script>