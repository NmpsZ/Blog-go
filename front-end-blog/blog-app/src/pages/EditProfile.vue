<template>
  <div class="edit-profile-container">
    <h2>Edit Profile</h2>
    <form @submit.prevent="updateProfile()">

      <div>
        <img
          v-if="previewImage || image"
          :src="previewImage || fullImageUrl"
          class="preview-image"
          alt="Profile Preview"
        />
        <input type="file" @change="onFileChange" class="file-input" />
      </div>

      <div class="form-group">
        <label for="username">Username:</label>
        <input v-model="username" type="text" id="username" required />
      </div>

      <div class="form-group">
        <label for="email">Email:</label>
        <input v-model="email" type="email" id="email" required />
      </div>

      <button type="submit">Save Changes</button>
    </form>
  </div>
</template>

<script>
import axios from "axios";
import Cookies from "js-cookie";
import { jwtDecode } from "jwt-decode";
axios.defaults.withCredentials = true;

export default {
  name: "EditProfile",
  data() {
    return {
      username: "",
      email: "",
      image: null,
      previewImage: null,
      userId: null,
      token: null,
      decodedToken: null,
    };
  },
  computed: {
    fullImageUrl() {
      return this.image ? `http://localhost:3000/${this.image}` : null;
    },
  },
  mounted() {
    this.checkLogin();
  },
  methods: {
    async checkLogin() {
      try {
        this.token = Cookies.get("token");
        if (!this.token) {
          this.$router.replace("/");
        }
        this.decodedToken = jwtDecode(this.token);
        this.userId = this.decodedToken.user_id;
        await this.loadProfile();
      } catch (err) {
        console.log(err);
      }
    },
    async loadProfile() {
      try {
        const response = await axios.get("http://localhost:3000/users/profile");
        this.username = response.data.data.username;
        this.email = response.data.data.email;
        this.image = response.data.data.image_user;
      } catch (error) {
        console.error("Error loading profile:", error);
      }
    },
    async updateProfile() {
      try {
        const formdata = new FormData();
        formdata.append("username", this.username);
        formdata.append("email", this.email);
        formdata.append("image", this.image);

        await axios.put(
          `http://localhost:3000/users/profile/${this.userId}`,
          formdata,
          {
            headers: {
              "Content-Type": "multipart/form-data",
            },
          }
        );
        alert("Profile updated successfully!");
      } catch (error) {
        console.error("Error updating profile:", error);
        alert("Failed to update profile.");
      }
    },
    onFileChange(e) {
      const file = e.target.files[0];
      if (file && file.type.startsWith("image/")) {
        this.previewImage = URL.createObjectURL(file);
        this.image = file;
      } else {
        this.previewImage = null;
      }
    },
  },
};
</script>

<style scoped>
.edit-profile-container {
  max-width: 400px;
  margin: 2rem auto;
  padding: 2rem;
  background: #f5f5f5;
  border-radius: 10px;
}
h2 {
  text-align: center;
}
.form-group {
  margin-bottom: 1rem;
}
label {
  display: block;
  margin-bottom: 0.25rem;
}
input {
  width: 100%;
  padding: 0.5rem;
  box-sizing: border-box;
}
button {
  width: 100%;
  padding: 0.75rem;
  background: #007bff;
  color: white;
  border: none;
  border-radius: 5px;
  cursor: pointer;
}
button:hover {
  background: #0056b3;
}
.file-input {
  padding: 12px;
  border: 1px solid white;
  border-radius: 8px;
  font-size: 16px;
  margin-bottom: 10px;
}
.preview-image {
  width: 120px;
  height: 120px;
  object-fit: cover;
  border-radius: 50%;
  border: 2px solid #007bff;
  display: block;
  margin: 10px auto;
}
</style>
