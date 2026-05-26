

<template>
  <div>
    <!-- <Navbar v-if="!isauthPage"/>
    <Blogfilter v-if="!isauthPage" />
    <Bloglist v-if="!isauthPage" /> -->
    <router-view /> 
  </div>

</template>

<script setup>
  import Navbar from './components/Navbar.vue';
  import Blogfilter from './components/Blogfilter.vue';
  // export default {
  //   computed:{
  //     isauthPage(){
  //       const authRoutes = ['/login','/register']
  //       return authRoutes.includes(this.$route.path)
  //     }
  //   }
  // }

  
</script>

<style>
body {
  font-family: system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif;
}
</style>
