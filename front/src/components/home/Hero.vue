<template>
    <section class="bg-blue-50">
  <div class="max-w-7xl mx-auto px-6 py-20 text-center">
    <h1 class="text-4xl md:text-5xl font-bold text-gray-900">
      Smart Hospital Management System
    </h1>

    <p class="mt-4 text-lg text-gray-600">
      Streamline patient care, records, billing, and appointments — all in one secure platform.
    </p>

    <div class="mt-6 flex justify-center gap-4">
      <RouterLink to="/register" class="px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700">
        Register
      </RouterLink>

      <RouterLink to="/login" class="px-6 py-3 border border-gray-300 rounded-lg hover:bg-gray-100">
        Login 
      </RouterLink>
    </div>
  </div>
</section>
</template>
<script setup>

</script>