<template>
  <div class="blog-list">
    <h1>My Blogs</h1>

    <div v-if="posts.length === 0" class="empty-state">
      <p class="message">You haven't written any blog posts yet.</p>
      <router-link to="/Blog/add" class="add-button">➕ Add Your First Blog</router-link>
    </div>

    <div v-else>
      <div class="grid">
        <div v-for="post in posts" :key="post.id.toString()" class="card">
          <img :src="`http://localhost:3000/${post.image_path}`" alt="Profile Image" class="blog-image">
          <h2>{{ post.title }}</h2>
          <span class="status-badge" :class="statusClass(post.status)">
            {{ post.status }}
          </span>
          <p class="excerpt">{{ post.content }}</p>
          <div class="meta">
            <span>📅 {{ post.created_at }}</span>
            <router-link :to="`/Blog/edit?id=${post.id}`" class="edit-link">Edit</router-link>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>

import axios from 'axios';
import { jwtDecode } from 'jwt-decode';
import Cookies from 'js-cookie';
axios.defaults.withCredentials = true;


export default{
    name:"viewBlog",
    data(){
        return{
            posts:[],
            token:null,
            decodedToken:null,
            userId:null
        }
    },
    
    mounted(){
        this.checkLogin()
    },
    
    methods:{

        async checkLogin(){
            try{
                this.token = Cookies.get("token")
                if (!this.token){
                    this.$router.push('/login')
                    return
                }
                this.decodedToken = jwtDecode(this.token)
                this.userId = this.decodedToken.user_id
                await this.loadBlog()

            }
            catch(err){
                console.error("Failed to load posts:", err.response?.data || err.message)
            }
        },

        async loadBlog(){
            try{
                const response = await axios.get(`http://localhost:3000/posts/user/${this.userId}`)
                console.log(response.data)
                this.posts = response.data
            }
            catch(err){
                console.log(err)
            }
        },

          statusClass(status) {
            switch (status.toLowerCase()) {
            case 'published':
                return 'published';
            case 'draft':
                return 'draft';
            default:
                return 'unknown';
            }
        }
    }
}

</script>

<style scoped>
.blog-list {
  padding: 24px;
}

h1 {
  font-size: 24px;
  margin-bottom: 20px;
  color: #222;
}

.empty-state {
  text-align: center;
  padding: 40px 20px;
  background-color: #f3f4f6;
  border-radius: 12px;
  color: #555;
}

.message {
  font-size: 16px;
  margin-bottom: 16px;
}

.add-button {
  background-color: #3b82f6;
  color: white;
  padding: 10px 20px;
  border-radius: 8px;
  text-decoration: none;
  font-weight: 500;
  transition: background-color 0.3s;
}

.add-button:hover {
  background-color: #2563eb;
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
}

.card {
  position: relative;
  padding: 16px;
  background-color: #fff;
  border: 1px solid #eee;
  border-radius: 12px;
  box-shadow: 0 2px 6px rgba(0,0,0,0.05);
  transition: box-shadow 0.2s;
}

.status-badge {
  display: inline-block;
  position: absolute;
  top: 12px;
  right: 12px;
  padding: 4px 10px;
  font-size: 12px;
  border-radius: 12px;
  font-weight: 500;
  text-transform: capitalize;
  background-color: #e5e7eb;
  color: #374151;
}

.card:hover {
  box-shadow: 0 4px 10px rgba(0,0,0,0.1);
}

h2 {
  font-size: 18px;
  margin-bottom: 10px;
  color: #111;
}

.excerpt {
  color: #555;
  font-size: 14px;
  margin-bottom: 12px;
}

.meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #888;
}

.edit-link {
  color: #4caf50;
  text-decoration: none;
}

.blog-image {
  width: 100%;
  height: 180px;
  object-fit: cover;
  border-radius: 10px;
  margin-bottom: 12px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

/* .status-badge {
  display: inline-block;
  border:1px solid black;
  padding: 4px 10px;
  font-size: 12px;
  border-radius: 12px;
  margin-bottom: 10px;
  font-weight: 500;
  text-transform: capitalize;
} */

.published {
  background-color: #d1fae5;
  color: #065f46;
}

.draft {
  background-color: #fef3c7;
  color: #92400e;
}

.unknown {
  background-color: #e5e7eb;
  color: #374151;
}
</style>