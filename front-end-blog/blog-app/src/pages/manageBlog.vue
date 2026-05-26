<template>
  <div class="layout">
    <Sidebar />
    <main class="content">
      <router-view />
    </main>
  </div>
</template>

<script>
import Sidebar from '../components/Sidebar.vue';

export default {
  name: "manageBlog",
  components: { Sidebar },
};
</script>

<style scoped>
.layout {
  display: flex;
  height: 100vh;
  background-color: #f9fafb;
}

.content {
  flex: 1;
  padding: 24px;
  overflow-y: auto;
}
</style>