<template>
  <div class="form-container">
    <h2>Add New Blog</h2>
    
    <form @submit.prevent="submitPost()" enctype="multipart/form-data">
      <input 
        type="text" 
        placeholder="Title" 
        v-model="title" 
        class="input-box" 
        required
      />
      
      <textarea 
        placeholder="Content" 
        v-model="content" 
        class="input-box-content" 
        rows="6"
        required
      ></textarea>
      
      <select v-model="status" class="input-box" required>
        <option value="">เลือกสถานะ</option>
        <option value="published">published</option>
        <option value="draft">draft</option>
      </select>

      <select v-model="category" class="input-box" required>
        <option value="">-- เลือกหมวดหมู่ --</option>
        <option 
          v-for="cat in categories" 
          :key="cat.ID" 
          :value="cat.ID"
        >
          {{ cat.name }}
        </option>
      </select>

      
      <input 
        type="file" 
        @change="onFileChange" 
        class="file-input" 
        accept="image/*"
      />
      
      <img v-if="previewImage" :src="previewImage" class="preview-image" />
    
      <button type="submit" class="submit-button" :disabled="isSubmitting">
        {{ isSubmitting ? 'sending...' : 'Submit' }}
      </button>
    </form>

    <div v-if="message" class="message" :class="{ 'error': messageType === 'error' }">
      {{ message }}
    </div>
  </div>
</template>

<script>
import axios from 'axios';
import Sidebar from '../components/Sidebar.vue';

export default {
  components: { Sidebar },
  name: "Addblog",
  data() {
    return {
      previewImage: null,
      title: null,
      content: null,
      status: null,
      image: null,
      message: null,
      category: null,         
      categories: [],  
      messageType: 'success',
      isSubmitting: false
    };
  },
  mounted(){
    this.fetchCategory();
  },
  methods: {
    onFileChange(e) {
      const file = e.target.files[0];
      if (file && file.type.startsWith("image/")) {
        this.previewImage = URL.createObjectURL(file);
        this.image = file; 
      } else {
        this.previewImage = null;
      }
    },

    async submitPost(){
      this.isSubmitting = true;
      this.message = null;
      
      const formData = new FormData()
      formData.append("title", this.title);
      formData.append("content", this.content);
      formData.append("status", this.status);
      formData.append("category", this.category);
      console.log("category output:",this.category)
      if (this.image) {
        formData.append("image", this.image);
      }
      
      try{
        const response = await axios.post("http://localhost:3000/posts", formData, {
          headers: {
            "Content-Type": "multipart/form-data"
          }
        })
        this.message = response.data.message;
        this.messageType = 'success';
        this.resetForm();
      }
      catch(err){
        this.message = "เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง";
        this.messageType = 'error';
        console.log(err);
      }
      finally {
        this.isSubmitting = false;
      }
    },
    
    async fetchCategory(){
      try {
        const res = await axios.get('http://localhost:3000/category');
        this.categories = res.data; 
        console.log("Categories data:", res.data); // ตรวจสอบโครงสร้างข้อมูล
      } catch (err) {
        console.error("โหลดหมวดหมู่ไม่สำเร็จ", err);
      }    
    },

    resetForm() {
      this.title = null;
      this.content = null;
      this.status = null;
      this.previewImage = null;
      this.image = null;
    }
  },
};
</script>

<style scoped>
.form-container {
  max-width: 500px;
  margin: 50px auto;
  padding: 30px;
  background-color: #fff;
  border-radius: 10px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

h2 {
  text-align: center;
  color: #333;
  margin-bottom: 30px;
}

.input-box,
.input-box-content,
.file-input {
  width: 100%;
  padding: 12px;
  margin-bottom: 15px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 16px;
  box-sizing: border-box;
}

.input-box:focus,
.input-box-content:focus {
  outline: none;
  border-color: #4CAF50;
}

.input-box-content {
  resize: vertical;
  font-family: inherit;
}

.preview-image {
  max-width: 100%;
  max-height: 200px;
  border-radius: 6px;
  margin-bottom: 15px;
  display: block;
}

.submit-button {
  width: 100%;
  padding: 12px;
  background-color: #4CAF50;
  color: white;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 16px;
  font-weight: bold;
}

.submit-button:hover:not(:disabled) {
  background-color: #45a049;
}

.submit-button:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}

.message {
  margin-top: 15px;
  padding: 10px;
  border-radius: 6px;
  text-align: center;
  background-color: #d4edda;
  color: #155724;
  border: 1px solid #c3e6cb;
}

.message.error {
  background-color: #f8d7da;
  color: #721c24;
  border: 1px solid #f5c6cb;
}
</style>