<template>
  
  <div class="flex flex-col min-h-screen bg-gray-50">
    <!-- ===== Fixed Navbar ===== -->
    <header class="bg-white shadow-sm fixed top-0 left-0 w-full z-10">
      <NavBar />
    </header>

    <div class="flex flex-1 pt-16">
      <!-- Sidebar -->
      <SideBar />

      <!-- Main Content -->
      <main class="ml-64 flex flex-col flex-1 overflow-y-auto">
        <section class="flex-grow p-6 bg-gray-100 min-h-[calc(100vh-8rem)]">
          <slot />
        </section>

        <!-- Footer -->
        <!-- <footer class="bg-white border-t border-gray-200"> -->
          <!-- <Footer /> -->
      </main>
    </div>
  </div>
</template>

<script setup>
import NavBar from '@/components/home/NavBar.vue';
import SideBar from '@/components/home/SideBar.vue';
// import Footer from '@/components/Footer.vue';

</script>
