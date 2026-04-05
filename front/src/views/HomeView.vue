<script setup>
import Hero from '@/components/home/Hero.vue';
import TheWelcome from '../components/TheWelcome.vue'
import Features from '@/components/home/Features.vue';
import Security from '@/components/home/Security.vue';
import Booking from '@/components/home/Booking.vue';
import TestMonial from '@/components/home/TestMonial.vue';
import NavBar from '@/components/home/NavBar.vue';
</script>

<template>
  <br>
  <NavBar/>
  <Hero/>

  <Features/>
  <Security/>
  <Booking/>
  <TestMonial/>
</template>
