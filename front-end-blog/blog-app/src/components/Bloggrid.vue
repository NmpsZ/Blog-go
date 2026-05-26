<template>
  <div class="blog-grid">
    <div class="blog-img">
      <img :src="image" alt="Blog Image" />
      <div class="category-pill">{{ category }}</div>
    </div>
    <div class="blog-date">
      <p>{{ date }} . {{ readTime }} min read</p>
    </div>
    <div class="blog-content">
      <p class="blog-title">{{ title }}</p>
      <p class="blog-description">{{ description }}</p>
    </div>
    <div class="blog-profile">
      <img :src="profileImage" alt="Profile" />
      <p>{{ username }}</p>
    </div>
  </div>
</template>

<script>
export default {
  name: "Bloggrid",
  props: {
    image: String,
    date: String,
    readTime: Number,
    title: String,
    description: String,
    username: String,
    profileImage: String,
    category: String,
  }
};
</script>

<style scoped>
.blog-grid {
  padding: 16px;
  background-color: #fff;
  display: flex;
  flex-direction: column;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.05);
  border-radius: 10px;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.blog-grid:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.12);
}

.blog-img {
  position: relative;
}

.blog-img img {
  width: 100%;
  height: 220px;
  object-fit: cover;
  border-radius: 10px;
}

.category-pill {
  position: absolute;
  top: 10px;
  left: 10px;
  background-color: #4b4b4b;
  color: white;
  padding: 8px 10px;
  border-radius: 20px;
  font-size: 14px;
}

.blog-date {
  font-size: 16px;
  color: #777;
  display: flex;
  justify-content: space-between;
  margin-top: 12px;
}

.blog-title {
  font-weight: bold;
  font-size: 1.5rem;
  margin-top: 8px;
  margin-bottom: 0;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
}

.blog-description {
  font-size: 16px;
  color: #444;
  line-height: 1.5;
  display: -webkit-box;
  margin: 0;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
}

.blog-profile {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
}

.blog-profile img {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  object-fit: cover;
}

.blog-profile p {
  margin: 0;
  font-size: 16px;
  color: #333;
  font-weight: 500;
}

@media (max-width: 600px){
  .blog-title{
    font-size:20px ;
  }

  .blog-description{
    font-size:14px ;
  }

  .blog-date{
    font-size: 14px;
  }

  .blog-profile p{
    font-size: 14px;
  }
}

</style>
