<template>
  <div class="profile-container">
    <div class="profile-card">
      <img :src="profileImageUrl" alt="Profile Image" class="profile-image" />
      <h2>{{ username }}</h2>
      <p>{{ email }}</p>
      <router-link to="/EditProfile">
          <button class="edit-button">Edit Profile</button>
      </router-link>
    </div>
  </div>
</template>

<script>
import axios from "axios";
import Cookies from "js-cookie";
import { jwtDecode } from 'jwt-decode';
axios.defaults.withCredentials = true;

export default {
  name: "Profile",
  data() {
    return {
      username: null,
      email: null,
      token: null,
      decodeToken:null,
      userId: null,
      image:null
    };
  },
  mounted() {
    this.checkLogin();
  },
  methods: {
    async checkLogin() {
      this.token = Cookies.get("token");
      if (!this.token) {
        this.$router.replace("/Login");
      }
      this.decodeToken = jwtDecode(this.token)
      this.userId = this.decodeToken.user_id
      await this.loadProfile()
    },
    async loadProfile() {
      try {
        const response = await axios.get(`http://localhost:3000/users/profile`)
        console.log(response.data)
        this.username = response.data.data.username;
        this.email = response.data.data.email;
        this.image = response.data.data.image_user || null;

        
      } catch (err) {
        console.log(err);
      }
    },
  },
  computed: {
  profileImageUrl() {
  if (this.image) {
    return `http://localhost:3000/${this.image}`; // สมมุติว่ารูปเก็บไว้ในโฟลเดอร์ public ของ server
  }
  return "https://via.placeholder.com/150"; // รูป default
    },
  },
};
</script>

<style scoped>
.profile-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 90vh;
  background: #f5f5f5;
}

.profile-card {
  background: white;
  padding: 40px;
  border-radius: 16px;
  box-shadow: 0 0 20px rgba(0, 0, 0, 0.1);
  text-align: center;
}

.profile-image {
  width: 120px;
  height: 120px;
  object-fit: cover;
  border-radius: 50%;
  margin-bottom: 20px;
}

h2 {
  margin-bottom: 10px;
  color: #333;
}

p {
  color: #666;
}

.edit-button {
  margin-top: 20px;
  padding: 10px 20px;
  background-color: #3b82f6;
  color: white;
  border: none;
  border-radius: 8px;
  font-weight: bold;
  font-size: 14px;
  cursor: pointer;
  transition: background-color 0.2s ease;
}

.edit-button:hover {
  background-color: #2563eb;
}
</style>
