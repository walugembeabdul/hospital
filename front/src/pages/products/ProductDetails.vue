<template>
  <CustomLayout>
    <div class="min-h-screen bg-gray-50 p-6">
      <div class="max-w-6xl mx-auto space-y-6" v-if="myProduct.product">

        <!-- Header -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
          <div class="flex flex-col md:flex-row md:justify-between md:items-start gap-4">

            <div>
              <p class="text-sm text-gray-500 mb-2">
                Product Details
              </p>

              <h1 class="text-3xl font-bold text-gray-800">
                {{ myProduct.product?.name }}
              </h1>

              <p class="text-sm text-gray-500 mt-2">
                Product ID: #{{ myProduct.product?.id }}
              </p>
            </div>

            <!-- Status Badge -->
            <div>
              <span
                class="px-4 py-2 rounded-full text-sm font-semibold"
                :class="statusClass"
              >
                {{ myProduct.product?.status }}
              </span>
            </div>
          </div>
        </div>

        <!-- Main Grid -->
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">

          <!-- Left Section -->
          <div class="lg:col-span-2 space-y-6">

            <!-- Basic Information -->
            <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
              <h2 class="text-lg font-semibold text-gray-800 mb-4">
                Basic Information
              </h2>

              <div class="grid grid-cols-1 md:grid-cols-2 gap-5">

                <div>
                  <p class="text-sm text-gray-500">Product Name</p>
                  <p class="font-medium text-gray-800">
                    {{ myProduct.product.name }}
                  </p>
                </div>

                <div>
                  <p class="text-sm text-gray-500">Category</p>
                  <p class="font-medium text-gray-800">
                    {{ myProduct.product.category }}
                  </p>
                </div>

                <div>
                  <p class="text-sm text-gray-500">Strength</p>
                  <p class="font-medium text-gray-800">
                    {{ myProduct.product.strength }}
                  </p>
                </div>

                <div>
                  <p class="text-sm text-gray-500">Formulation</p>
                  <p class="font-medium text-gray-800">
                    {{ myProduct.product.formulation }}
                  </p>
                </div>

              </div>
            </div>

            <!-- Description -->
            <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
              <h2 class="text-lg font-semibold text-gray-800 mb-4">
                Description
              </h2>

              <p class="text-gray-600 leading-relaxed">
                {{ myProduct.product.description }}
              </p>
            </div>
          </div>

          <!-- Right Section -->
          <div class="space-y-6">

            <!-- Inventory Info -->
            <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
              <h2 class="text-lg font-semibold text-gray-800 mb-4">
                Inventory Info
              </h2>

              <div class="space-y-4">

                <div>
                  <p class="text-sm text-gray-500">Expiry Date</p>
                  <p class="font-medium text-gray-800">
                    {{ formatDate(myProduct.product.expired_date) }}
                  </p>
                </div>

                <div>
                  <p class="text-sm text-gray-500">Created By</p>
                  <p class="font-medium text-gray-800">
                    {{ myProduct.product.creator }}
                  </p>
                </div>

              </div>
            </div>

            <!-- Actions -->
            <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
              <h2 class="text-lg font-semibold text-gray-800 mb-4">
                Quick Actions
              </h2>

              <div class="space-y-3">

                <button
                  class="w-full bg-blue-600 hover:bg-blue-700 text-white py-3 rounded-xl font-medium transition"
                >
                  Edit Product
                </button>

                <button
                  class="w-full bg-green-600 hover:bg-green-700 text-white py-3 rounded-xl font-medium transition"
                >
                  Restock Product
                </button>

                <button
                  class="w-full bg-yellow-500 hover:bg-yellow-600 text-white py-3 rounded-xl font-medium transition"
                >
                  Mark as Low Stock
                </button>

                <button
                  class="w-full bg-red-100 hover:bg-red-200 text-red-600 py-3 rounded-xl font-medium transition"
                >
                  Archive Product
                </button>

              </div>
            </div>

          </div>
        </div>

      </div>
      <div v-else class="text-center py-10">
  Loading product details...
</div>
    </div>
  </CustomLayout>
</template>

<script setup>
import { computed, onMounted } from "vue";
import { useRoute } from "vue-router";
import CustomLayout from "@/Layouts/CustomLayout.vue";
import useProductsStore from "@/stores/products";


const route = useRoute();
const id = route.params.id;
const myProduct=useProductsStore()
onMounted(async ()=>{
  await myProduct.GetProductDetails(id)
})

const formatDate = (date) => {
  if (!date) return "N/A";

  return new Date(date).toLocaleDateString();
};
</script>