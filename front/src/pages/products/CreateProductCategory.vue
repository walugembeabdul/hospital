<template>
  <CustomLayout>
    <div class="min-h-screen bg-gray-50 p-6">
      <div class="max-w-2xl mx-auto">

        <!-- Header -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 mb-6">
          <h1 class="text-2xl font-bold text-gray-800">
            Create Product Category
          </h1>
          <p class="text-gray-500 mt-2">
            Add a new pharmacy product category
          </p>
        </div>

        <!-- Form -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
          <form @submit.prevent="submitCategory" class="space-y-5">

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Category Name
              </label>
              <input
                v-model="form.name"
                name="name"
                type="text"
                placeholder="Enter category name"
                class="w-full border border-gray-200 rounded-xl px-4 py-3 focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Description
              </label>
              <textarea
                v-model="form.description"
                name="description"
                rows="5"
                placeholder="Enter category description"
                class="w-full border border-gray-200 rounded-xl px-4 py-3 focus:outline-none focus:ring-2 focus:ring-blue-500"
              ></textarea>
            </div>

            <button
              type="submit"
              class="cursor-pointer w-full bg-blue-600 hover:bg-blue-700 text-white py-3 rounded-xl font-medium transition"
            >
              Create Category
            </button>

          </form>
        </div>

      </div>
    </div>
  </CustomLayout>
</template>

<script setup>
import {  ref } from "vue";
import CustomLayout from "@/Layouts/CustomLayout.vue";
import UseCategoryStore from "@/stores/category";
import { useRoute, useRouter } from "vue-router";

const loading =ref(false)
const myCategory=UseCategoryStore()
const route=useRouter()
const form = ref({
  name: "",
  description: "",
});

async function submitCategory () {
  console.log("clicked ...")
 try {
   loading.value=true
  await myCategory.AddNewCategory(form.value)
  form.value={
    name: "",
    description: "",
  }
  route.push({name:"all_categories"})
 } catch (error) {
  
 }finally{
  loading.value=false
 }
};
</script>