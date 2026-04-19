<template>
  <CustomLayout>
    <div class="min-h-screen bg-gray-50 p-6">
      <div class="max-w-4xl mx-auto">

        <!-- Header -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 mb-6">
          <h1 class="text-2xl font-bold text-gray-800">
            Register New Product
          </h1>
          <p class="text-gray-500 mt-2">
            Add a new pharmacy product to inventory
          </p>
        </div>

        <!-- Form -->
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
          <form @submit.prevent="submitProduct" class="space-y-5">

            <div class="grid grid-cols-1 md:grid-cols-2 gap-5">

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Product Name
                </label>
                <input
                required
                  v-model="form.name"
                  type="text"
                  placeholder="Enter product name"
                  class="w-full border border-gray-200 rounded-xl px-4 py-3"
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Category
                </label>
                <select
                  v-model="form.category_id"
                  required
                  class="w-full border border-gray-200 rounded-xl px-4 py-3"
                >
                  <option value="">Select category</option>
                  <option
                    v-for="category in myCategory.categories"
                    :key="category.id"
                    :value="category.id"
                  >
                    {{ category.name }}
                  </option>
                </select>
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Expiry Date
                </label>
                <input
                  v-model="form.expired_date"
                  type="date"
                  class="w-full border border-gray-200 rounded-xl px-4 py-3"
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Strength
                </label>
                <input
                  v-model="form.strength"
                  type="text"
                  placeholder="e.g 500mg"
                  class="w-full border border-gray-200 rounded-xl px-4 py-3"
                  required
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Formulation
                </label>
                <input
                  v-model="form.formulation"
                  type="text"
                  placeholder="Tablet / Syrup / Injection"
                  required
                  class="w-full border border-gray-200 rounded-xl px-4 py-3"
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Stock Quantity
                </label>
                <input
                  v-model.number="form.stock"
                  type="number"
                  placeholder="Enter stock quantity"
                  class="w-full border border-gray-200 rounded-xl px-4 py-3"
                  required
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Price (UGX)
                </label>
                <input
                  v-model.number="form.price"
                  type="number"
                  placeholder="Enter product price"
                  class="w-full border border-gray-200 rounded-xl px-4 py-3"
                  required
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Status
                </label>
                <select
                  v-model="form.status"
                  class="w-full border border-gray-200 rounded-xl px-4 py-3"
                  required
                >
                  <option :value="null">Select status</option>
                  <option v-for="s in myStatuses.productStatuses" :value="s" :key="s">
                    {{ s }}
                  </option>
                </select>
              </div>

            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Description
              </label>
              <textarea
                v-model="form.description"
                rows="5"
                placeholder="Enter product description"
                required
                class="w-full border border-gray-200 rounded-xl px-4 py-3"
              ></textarea>
            </div>

            <button
              type="submit"
              class="w-full bg-green-600 hover:bg-green-700 text-white py-3 rounded-xl font-medium transition"
              :disabled="loading"
            >
              Register Product
            </button>

          </form>
        </div>

      </div>
    </div>
  </CustomLayout>
</template>

<script setup>
import { onMounted, reactive, ref } from "vue";
import CustomLayout from "@/Layouts/CustomLayout.vue";
import UseCategoryStore from "@/stores/category";
import useProductsStore from "@/stores/products";
import USeStatusStore from "@/stores/statuses";

const myStatuses=USeStatusStore()
const myCategory=UseCategoryStore()
onMounted(async()=>{
  await myCategory.getCategories()
  await myStatuses.GetProductStatuses()
})
const myProduct=useProductsStore()
const loading=ref(false)
const form = ref({
  name: "",
  category_id: null,
  expired_date: "",
  strength: "",
  formulation: "",
  description: "",
  status: "",
  price: 0,
  stock: 0,
});

async function submitProduct ()  {
  console.log("submitting", form.value.status)

  try {
    loading.value=true
    if (! form.value.expired_date){
      return alert("Please select an expiry date")
    }
    const formattedDate=new Date(form.value.expired_date).toISOString()
    await myProduct.AddNewProduct({
      
      ...form.value,
      
      expired_date:formattedDate
    })
  } catch (error) {
    
  }finally{
    loading.value=false
  }
};
</script>