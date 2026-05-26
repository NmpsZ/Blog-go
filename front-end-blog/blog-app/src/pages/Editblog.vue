<template>
  <div class="edit-container">
    <h1>Edit Blog</h1>

    <form @submit.prevent="submitEdit" class="edit-form">
      <label>
        Title:
        <input type="text" v-model="title" required />
      </label>

      <label>
        Content:
        <textarea v-model="content" rows="6" required></textarea>
      </label>

      <label>
        Image:
        <input type="file" @change="handleImage" />
      </label>

      <div class="preview" v-if="previewImage">
        <p>Preview:</p>
        <img :src="previewImage" alt="Preview" />
      </div>

      <label>
        Status:
        <select v-model="status">
          <option value="published">Published</option>
          <option value="draft">Draft</option>
        </select>
      </label>

      <button type="submit">Update</button>
    </form>
  </div>
</template>


<script>
import axios from "axios";
export default {
    name:'Editblog',
    data(){
        return{
            blogId:null,
            title:null,
            content:null,
            previewImage:null,
            status:null,
            imagefile:null
        }
    },
    mounted(){
        this.blogId = this.$route.query.id;
        console.log(this.blogId)
        this.loadblog();
    },
    methods:{
        async loadblog(){
            try{
                const response = await axios.get(`http://localhost:3000/posts/${this.blogId}`)
                this.title = response.data.title
                this.content = response.data.content
                this.previewImage = `http://localhost:3000/${response.data.image_path}`
                this.status = response.data.status
            }
            catch(err){
                console.log(err)
            }
        },

        async submitEdit(){
            const formdata = new FormData()
            formdata.append("title",this.title)
            formdata.append("content",this.content)
            formdata.append("image",this.imagefile)
            formdata.append("status",this.status)

            try{
                const response = await axios.put(`http://localhost:3000/posts/${this.blogId}`,formdata,
                   {
                      headers: {
                        "Content-Type": "multipart/form-data",
                      },
                    }
                )
                if (response.data.isUpdate){
                  alert(response.data.message)
                  this.$router.push('/')
                }
            }
            catch(err){
                console.log(err)
                alert("Update post failed")
            }
        },

        handleImage(e) {
          const file = e.target.files[0];
          if (file && file.type.startsWith("image/")) {
            this.previewImage = URL.createObjectURL(file);
            this.imagefile = file;
          } else {
            this.previewImage = null;
          }
        },
    }

}
</script>

<style scoped>
.edit-container {
  max-width: 700px;
  margin: auto;
  padding: 24px;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

h1 {
  font-size: 24px;
  margin-bottom: 20px;
}

.edit-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.edit-form input[type="text"],
.edit-form textarea,
.edit-form select {
  width: 100%;
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
}

button {
  padding: 10px 16px;
  background-color: #3b82f6;
  color: white;
  border: none;
  border-radius: 8px;
  font-weight: bold;
  cursor: pointer;
}

button:hover {
  background-color: #2563eb;
}

.preview img {
  max-width: 100%;
  margin-top: 8px;
  border-radius: 8px;
}
</style>