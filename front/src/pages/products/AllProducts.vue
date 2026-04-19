<template>
  <CustomLayout>
    <div class="min-h-screen bg-gray-50 p-6">
      <div class="max-w-7xl mx-auto">

        <!-- Header -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 mb-6">
          <h1 class="text-2xl font-bold text-gray-800">
            Pharmacy Products
          </h1>
          <p class="text-gray-500 mt-2">
            View and manage all registered products
          </p>
        </div>

        <!-- Products Table -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
          <div class="overflow-x-auto">
            <table class="w-full">
              <thead class="bg-gray-100">
                <tr>
                  <th class="px-6 py-4 text-left">ID</th>
                  <th class="px-6 py-4 text-left">Product</th>
                  <th class="px-6 py-4 text-left">Category</th>
                  <th class="px-6 py-4 text-left">Strength</th>
                  <th class="px-6 py-4 text-left">Formulation</th>
                  <th class="px-6 py-4 text-left">Expiry</th>
                  <th class="px-6 py-4 text-left">Status</th>
                  <th class="px-6 py-4 text-left">Created By</th>
                  <th class="px-6 py-4 text-center">Actions</th>
                </tr>
              </thead>

              <tbody>
                <tr
                  v-for="product in myProduct.products"
                  :key="product.id"
                  class="border-t hover:bg-gray-50"
                >
                  <td class="px-6 py-4">
                    #{{ product.id }}
                  </td>

                  <td class="px-6 py-4 font-medium">
                    {{ product.name }}
                  </td>

                  <td class="px-6 py-4">
                    {{ product.category }}
                  </td>

                  <td class="px-6 py-4">
                    {{ product.strength }}
                  </td>

                  <td class="px-6 py-4">
                    {{ product.formulation }}
                  </td>

                  <td class="px-6 py-4">
                    {{ product.expired_date }}
                  </td>

                  <td class="px-6 py-4">
                    <span
                      class="px-3 py-1 rounded-full text-sm"
                      :class="product.status === 'available'
                        ? 'bg-green-100 text-green-700'
                        : 'bg-red-100 text-red-600'"
                    >
                      {{ product.status }}
                    </span>
                  </td>

                  <td class="px-6 py-4">
                    {{ product.creator }}
                  </td>

                  <td class="px-6 py-4">
                    <div class="flex justify-center gap-3">
                     <RouterLink :to="{name:'product_details',params:{id:product?.id}}">
                       <button class="bg-blue-100 text-blue-600 px-4 py-2 rounded-lg text-sm">
                        View
                      </button>
                     </RouterLink>

                      <button class="bg-yellow-100 text-yellow-700 px-4 py-2 rounded-lg text-sm">
                        Edit
                      </button>

                      <button class="bg-red-100 text-red-600 px-4 py-2 rounded-lg text-sm">
                        Delete
                      </button>
                    </div>
                  </td>
                </tr>

                <tr v-if="!myProduct.products.length">
                  <td colspan="9" class="text-center py-8 text-gray-500">
                    No products found
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

      </div>
    </div>
  </CustomLayout>
</template>

<script setup>
import { onMounted, ref } from "vue";
import CustomLayout from "@/Layouts/CustomLayout.vue";
import useProductsStore from "@/stores/products";

const myProduct=useProductsStore()
onMounted(async ()=>{
  await myProduct.getProducts()
})
</script>