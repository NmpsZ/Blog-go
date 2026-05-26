<template>
  <div class="dashboard">
    <aside class="sidebar">
      <div class="logo">🌟 My Blog</div>

      <section class="section">
        <p class="section-title">BLOG</p>
        <router-link to="/Blog" class="nav-link" exact-active-class="active">
          <span class="icon">📄</span>
          <span>View Blogs</span>
        </router-link>
        <router-link to="/Blog/add" class="nav-link" exact-active-class="active">
          <span class="icon">➕</span>
          <span>Add Blog</span>
        </router-link>
        <!-- <router-link to="/EditBlog" class="nav-link" exact-active-class="active">
          <span class="icon">✏️</span>
          <span>Edit Blog</span>
        </router-link> -->
      </section>
    </aside>
  </div>
</template>

<script>
export default {
  name: "Sidebar",
};
</script>

<style scoped>
.dashboard {
  display: flex;
  height: 100vh;
  background-color: #f9fafb;
  font-family: "Inter", sans-serif;
}

.sidebar {
  width: 260px;
  background-color: #ffffff;
  border-right: 1px solid #e5e7eb;
  display: flex;
  flex-direction: column;
  padding: 24px;
}

.logo {
  font-weight: 700;
  font-size: 20px;
  margin-bottom: 24px;
}

.section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.section-title {
  font-size: 12px;
  font-weight: 500;
  color: #9ca3af;
  margin-bottom: 4px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.nav-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 8px;
  color: #374151;
  text-decoration: none;
  transition: 0.2s;
  font-size: 14px;
}

.nav-link:hover {
  background-color: #f3f4f6;
}

.active {
  background-color: #e0f2fe;
  color: #0284c7;
  font-weight: 600;
}

.icon {
  font-size: 18px;
}

.bottom-section {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

</style>
