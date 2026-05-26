<template>
  <Navbar />
  <div class="hero" id="home" :style="backgroundStyle">
    <div class="overlay">
      <div class="text-left">
        <div class="category">
          <p>{{ currentPost.categories?.[0]?.name || 'default'}}</p>
        </div>
        <h1>{{ currentPost.title }}</h1>
        <p>{{ currentPost.content }}</p>
      </div>
      <div class="text-right">
        <div class="user-info">
          <img :src="getImageUrl(currentPost.image_user)" alt="image_profile" class="profile-img" />
          <div class="user-details">
            <p>{{ currentPost.username }}</p>
            <p>{{ currentPost.created_at }}</p>
          </div>
        </div>
      </div>
      <div class="dots">
        <span
          v-for="(post, index) in Slideposts"
          :key="index"
          :class="{ active: currentIndex === index }"
          class="dot"
          @click="goToSlide(index)"
        ></span>
      </div>
    </div>
  </div>

  <Blogfilter  @filtered="onFilteredPosts"/>

  <div v-if="paginatedPosts.length === 0" class="no-data-container">
    <p class="no-data-text">No posts available.</p>
  </div>

  <div v-else class="blog-grid-wrapper">
    <Bloggrid
      v-for="(post, index) in paginatedPosts"
      :key="index"
      :image="getImageUrl(post.image_path)"
      :date="post.created_at"
      :readTime="post.readTime || 10"
      :title="post.title"
      :description="post.content"
      :username="post.username"
      :profileImage="getImageUrl(post.image_user)"
      :category="post.categories?.[0]?.name || 'default'"     
    />
  </div>

  <Paginationbutton
    :currentPage="currentPage"
    :perPage="perPage"
    :totalPosts="posts.length"
    @update-page="handlePageChange"
  />

  <HighlightCards class="highlight-cards" />
  <Footerblog />
</template>

<script>
import Navbar from '../components/Navbar.vue';
import Blogfilter from '../components/Blogfilter.vue';
import Bloggrid from '../components/Bloggrid.vue';
import Paginationbutton from '../components/paginationbutton.vue';
import Footerblog from '../components/footerblog.vue';
import HighlightCards from '../components/HighlightCards.vue';
import axios from 'axios';

export default {
  name: "Home",
  components: { Navbar, Blogfilter, Bloggrid, Paginationbutton, Footerblog, HighlightCards },
  data() {
    return {
      Slideposts: [],
      posts: [], // ให้แน่ใจว่าเริ่มต้นเป็น array เสมอ
      currentIndex: 0,
      currentPage: 1,
      perPage: 3,
      intervalId: null,
    };
  },
  computed: {
    currentPost() {
      return this.Slideposts[this.currentIndex] || {};
    },
    paginatedPosts() {
      // เพิ่มการตรวจสอบ null safety
      if (!this.posts || !Array.isArray(this.posts)) {
        return [];
      }
      
      const start = (this.currentPage - 1) * this.perPage;
      const end = start + this.perPage;
      return this.posts.slice(start, end);
    },
    backgroundStyle() {
      return {
        backgroundImage: this.currentPost.image_path
          ? `url(http://localhost:3000/${this.currentPost.image_path})`
          : `url('https://source.unsplash.com/1600x900/?nature,blog')`,
        backgroundSize: 'cover',
        backgroundPosition: 'center',
      };
    },
  },
  methods: {
    async loadBlogs() {
      try {
        const res = await axios.get('http://localhost:3000/post/rand');
        // ตรวจสอบว่าได้ข้อมูลกลับมาหรือไม่
        this.Slideposts = res.data || [];
        this.startSlideShow();
        console.log("Posts data:", this.Slideposts);
      } catch (err) {
        console.error("Error loading blogs:", err);
        this.Slideposts = []; // fallback เป็น array ว่าง
      }
    },
    async loadAllblog() {
      try {
        const response = await axios.get('http://localhost:3000/posts');
        // ตรวจสอบและ fallback ถ้าไม่ได้ข้อมูล
        this.posts = response.data || [];
        console.log("data out:", this.posts);
      } catch (err) {
        console.error("Error loading all blogs:", err);
        this.posts = []; // fallback เป็น array ว่าง
      }
    },
    startSlideShow() {
      // ตรวจสอบว่ามีข้อมูลก่อนเริ่ม slideshow
      if (this.Slideposts.length > 0) {
        this.intervalId = setInterval(() => {
          this.currentIndex = (this.currentIndex + 1) % this.Slideposts.length;
        }, 5000);
      }
    },
    goToSlide(index) {
      this.currentIndex = index;
    },
    getImageUrl(path) {
      if (!path) return null;
      return `http://localhost:3000/${path}`;
    },
    scrollToHash() {
      this.$nextTick(() => {
        if (this.$route.hash) {
          try {
            const el = document.querySelector(this.$route.hash);
            if (el) el.scrollIntoView({ behavior: 'smooth' });
          } catch (e) {
            console.error("Invalid selector:", e);
          }
        }
      });
    },
    handlePageChange(newPage) {
      this.currentPage = newPage;
    },
    onFilteredPosts(filteredPosts) {
      // ตรวจสอบและ fallback ถ้าไม่ได้ข้อมูล
      this.posts = filteredPosts || [];
      // reset pagination before filter
      this.currentPage = 1; 
    }
  },
  watch: {
    '$route.hash': 'scrollToHash'
  },
  mounted() {
    this.loadBlogs();
    this.loadAllblog();
    this.scrollToHash();
  },
  beforeDestroy() {
    if (this.intervalId) {
      clearInterval(this.intervalId);
    }
  },
};
</script>
<style scoped>

.hero {
  position: relative;
  width: 100%;
  height: 700px;
  color: white;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  transition: background-image 1s ease-in-out;
}

.overlay {
  width: 100%;
  padding: 2rem;
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  /* background: linear-gradient(to top, rgba(0, 0, 0, 0.7), transparent); */
}

.text-left {
  max-width: 50%;
  margin-bottom: 15px;
}

.text-right {
  text-align: right;
  margin-bottom: 20px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 10px;
  justify-content: flex-end;
}

.profile-img {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
  border: 2px solid white;
  margin-bottom:28px ;
}

.user-details {
  text-align: left;
  color: white;
}

.username {
  font-weight: bold;
}

.date {
  font-size: 0.9rem;
  opacity: 0.8;
}

.dots {
  position: absolute;
  bottom: 20px;
  left: 62px;
  transform: translateX(-50%);
}

.category {
  display: inline-block;
  padding: 1px 13px; 
  background: #4b4b4b; 
  color: #ffffff;
  border-radius: 20px; 
  font-size: 12px; 
  font-weight: normal;
}

.dot {
  height: 12px;
  width: 12px;
  margin: 0 5px;
  background-color: transparent;
  border-radius: 50%;
  display: inline-block;
  cursor: pointer;
  transition: background-color 0.3s ease;
  border:1px solid rgb(255, 255, 255);
}

.dot.active {
  background-color: white;
}

.blog-grid-wrapper {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
  padding: 1rem;
}

.highlight-cards{
  margin-top:30px ;
}

.no-data-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 300px;
  width: 100%;
  text-align: center;
}

.no-data-text {
  font-size: 20px;
  color: #999;
}

@media (max-width: 768px) and (min-width: 601px) {
  .blog-grid-wrapper {
    grid-template-columns: repeat(2, 1fr);
  }
}

/*Phones*/

@media (max-width: 600px) {
  .hero {
    height: 500px;
    min-height: 400px;
    padding: 1rem 0;
  }

  .overlay {
    flex-direction: column;
    align-items: flex-start;
    padding: 1rem;
  }

  .text-left {
    max-width: 100%;
    margin-bottom: 1rem;
  }

  .text-left h1 {
    font-size: 18px;
    line-height: 1.3;
    margin-bottom: 0.5rem;
  }

  .text-left p {
    font-size: 14px;
    width: 100%;
  }

  .text-right {
    width: 100%;
    text-align: left;
    margin-bottom: 1rem;
  }

  .user-info {
    font-size:14px;
    justify-content: end;
  }

  .blog-grid-wrapper {
    grid-template-columns: 1fr;
    padding: 0.5rem;
  }

  .category{
    margin-left: -10px ;
  }

  .category p {
    font-size: 12px;      
    padding: 3px 2px; 
    
  }

  .dots {
    position: absolute;
    bottom: 20px;
    left: 1rem;          
    transform: none;       
  }

  .profile-img {
    width: 35px;
    height: 35px;
    margin-bottom: 15px;
  }

  .no-data-text{
    font-size: 16px;
  }
}
</style>
