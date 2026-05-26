<template>
  <div class="blogfilter-container" id="about">
    <h1 class="title">Blog</h1>
    <p class="subtitle">Sharing ideas, stories, and a little bit of everything.</p>

    <div class="category">
      <div class="left-buttons">
        <button class="category-btn" @click="getAllPosts()">All</button>
        <button class ="category-btn" v-for="cat in categories" :key="cat.id" @click="categoryfilter(cat)">
          {{ cat.name }}
        </button>
      </div>

      <div class="sort-wrapper">
        <label for="sort" class="sort">Sort by:</label>
        <select id="sort" v-model="selectedSort" @change="onSortChange">
          <option value="newest">Newest</option>
          <option value="oldest">Oldest</option>
          <option value="title">Title</option>
        </select>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios';
export default {
  name: "Blogfilter",
  data() {
    return {
      categories: [],
      selectedSort: "newest",
      posts:[]
    };
  },
  mounted() {
    this.getCategory();
  },
  methods: {
    async getCategory() {
      const response = await axios.get(`http://localhost:3000/category`);
      this.categories = response.data;
    },
    async categoryfilter(cat){
      console.log("data output :",cat)
      const categoryId = cat.id
      try {
        const response = await axios.get(`http://localhost:3000/category/${categoryId}`);
        this.posts = response.data
        this.$emit('filtered',this.posts)
      } catch (error) {
        console.log(error)
      }
    },
    async getAllPosts(){
      try {
        const response = await axios.get(`http://localhost:3000/posts`)
        this.posts = response.data
        this.$emit('filtered',this.posts)
      } catch (error) {
        console.log(error)
      }
    },
    async onSortChange(){
      try{
        const response = await axios.get(`http://localhost:3000/posts/sorted?sort=${this.selectedSort}`)
        this.posts = response.data
        this.$emit('filtered',this.posts)
      }
      catch(error){
        console.log(error)
      }
    }
  }
};
</script>

<style scoped>
.category {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.title{
  font-weight:500;
}

.subtitle{
  color:#4b4b4b;
  font-weight: 500;
}

.blogfilter-container{
  margin-left: 20px;
}
.sort-side {
  display: flex;
  align-items: center;
  gap: 8px;
}
.left-buttons {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.category-btn{
    background: white;
    padding: 15px;
    font-weight: bold;
    font-size: 16px;
    border: none;
    border-radius:5px;
    cursor: pointer;
    transition: background 0.3s ease, color 0.3s ease;
}

.category-btn:hover{
    background: #f1f1f1;
    padding: 15px;
    font-weight: bold;
    font-size: 16px;
    border: none;
    border-radius:5px ;
    cursor: pointer;
}
.sort-wrapper {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 1rem;
  color: white;
}

.sort{
  color:#4b4b4b;
  font-weight: 500;
}

.sort-wrapper label {
  font-size: 0.9rem;
}

.sort-wrapper select {
  padding: 5px 30px 5px 10px; 
  margin-right:20px;
  border-radius: 8px;
  border: 2px solid rgb(231, 231, 231);
  background-color: #ffffff;
  color: #4b4b4b;
  font-size: 0.85rem;
  font-weight: bold;
  cursor: pointer;
  transition: background-color 0.3s;
  appearance: none;
  background-image: url("data:image/svg+xml,%3Csvg width='10' height='6' viewBox='0 0 10 6' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath d='M1 1l4 4 4-4' stroke='%23000000' stroke-width='2' fill='none'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 12px center; 
  background-size: 12px;
}

.sort-wrapper select:hover {
  background-color: #ffffff;
}

@media (max-width: 600px){
  .title{
    font-size: 1.5rem;
  }
  .subtitle{
    font-size: 14px;
    width: 100%;
  }
   .category {
    flex-direction: column;
    gap: 10px;
    align-items: flex-start;
  }

  .left-buttons {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    width: 100%;
    gap: 8px;
  }

  .category-btn {
    font-size: 11px;
    padding: 10px;
    text-align: center;
    width: 100%; 
  }

  .sort-wrapper {
    width: 100%;
    justify-content: flex-start;
    margin-top: 10px;
    gap: 6px;
    flex-wrap: wrap;
  }

  .sort-wrapper label {
    font-size: 11px;
    font-weight: 500;
  }

  .sort-wrapper select {
    font-size: 11px;
    padding: 5px 25px 5px 10px;
    border-radius: 6px;
    margin-right: 0;
    width: auto;
    min-width: 100px;
    background-position: right 10px center;
  }
}
</style>
