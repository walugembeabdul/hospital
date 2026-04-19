<template>
  <CustomLayout>
    <div class="min-h-screen bg-gray-50 p-6">
      <div class="max-w-6xl mx-auto">

        <!-- Header -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 mb-6">
          <h1 class="text-2xl font-bold text-gray-800">
            Product Categories
          </h1>
          <p class="text-gray-500 mt-2">
            View and manage all pharmacy product categories
          </p>
        </div>

        <!-- Categories Table -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
          <div class="overflow-x-auto">
            <table class="w-full">
              <thead class="bg-gray-100">
                <tr>
                  <th class="text-left px-6 py-4 text-sm font-semibold text-gray-700">
                    ID
                  </th>
                  <th class="text-left px-6 py-4 text-sm font-semibold text-gray-700">
                    Category Name
                  </th>
                  <th class="text-left px-6 py-4 text-sm font-semibold text-gray-700">
                    Description
                  </th>
                  <th class="text-left px-6 py-4 text-sm font-semibold text-gray-700">
                    Created By
                  </th>
                  <th class="text-center px-6 py-4 text-sm font-semibold text-gray-700">
                    Actions
                  </th>
                </tr>
              </thead>

              <tbody>
                <tr
                  v-for="category in myCategories.categories"
                  :key="category.id"
                  class="border-t hover:bg-gray-50"
                >
                  <td class="px-6 py-4 text-sm text-gray-700">
                    #{{ category.id }}
                  </td>

                  <td class="px-6 py-4 font-medium text-gray-800">
                    {{ category.name }}
                  </td>

                  <td class="px-6 py-4 text-sm text-gray-600">
                    {{ category.description }}
                  </td>

                  <td class="px-6 py-4 text-sm text-gray-600">
                    {{ category.creator }}
                  </td>

                  <td class="px-6 py-4">
                    <div class="flex justify-center gap-3">
                      <button class="bg-blue-100 text-blue-600 px-4 py-2 rounded-lg text-sm">
                        View
                      </button>

                      <button class="bg-red-100 text-red-600 px-4 py-2 rounded-lg text-sm">
                        Delete
                      </button>
                    </div>
                  </td>
                </tr>

                <tr v-if="!myCategories.categories.length">
                  <td colspan="5" class="text-center py-8 text-gray-500">
                    No categories found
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
import UseCategoryStore from "@/stores/category";

const myCategories=UseCategoryStore()
onMounted(async()=>{
  await myCategories.getCategories()
})
</script>