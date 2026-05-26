<template>
  <div class="register-container">
    <div class="register-box">
      <div class="register-image">
        <img src="../assets/pic/register-img.gif" alt="Register image" />
      </div>
      <div class="register-form">
        <form @submit.prevent="handleRegister()">
        <h1>Register</h1>
        <div class="form-group">
          <input type="text" placeholder="Full Name" v-model="username"/>
          <input type="text" placeholder="Email" v-model="email" />
          <input type="password" placeholder="Password" v-model="password" />
          <input type="password" placeholder="Confirm Password" v-model="confirmpassword" />
          <label>
            <input type="checkbox" v-model="isChecked" />
            I agree to the terms and conditions
          </label>
          <button class="register-btn" :disabled="!isChecked">Register</button>
        </div>
         <div v-if="message" class="register-message" :class="{ success: isRegister, error: !isRegister }">
            {{ message }}
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios';

export default {
  name: "Register",
  data() {
    return {
      isChecked: false,
      username:null,
      email:null,
      password:null,
      confirmpassword:null,
      isRegister:null,
      message:null
    };
  },
  methods:{
    async handleRegister(){
        let users = {
            username:this.username,
            email:this.email,
            password:this.password,
            confirmpassword:this.confirmpassword
        }

        try{
            const response = await axios.post(`http://localhost:3000/auth/signup`,users)
            this.isRegister = response.data.isRegister
            this.message = response.data.message

            if (this.isRegister){
                this.$router.push('/')         
            }
            
        }catch(err){
            if (err.response && err.response.data) {
                this.isRegister = false
                this.message = err.response.data.message || "Registration failed"
            } else {
                this.message = "An error occurred"
            }
            console.log(err)
        }
    }
  }
};
</script>

<style scoped>

.register-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  background: #f9f9f9;
}

.register-box {
  display: flex;
  width: 1000px;
  height: 500px;
  box-shadow: 0 0 10px rgba(0, 0, 0, 0.1);
  border-radius: 10px;
  overflow: hidden;
  background: #fff;
}

.register-image {
  flex: 1;
  background: #eee;
}

.register-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.register-form {
  flex: 1;
  padding: 2rem;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.form-group input[type="text"],
.form-group input[type="password"] {
  display: block;
  margin-bottom: 1rem;
  padding: 0.5rem;
  width: 96%;
  border: 1px solid #ccc;
  border-radius: 4px;
}

.form-group label {
  font-size: 0.9rem;
  margin-top: 0.5rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.register-btn{
    margin-top: 15px;
    width: 100%;
    padding-top: 15px;
    padding-bottom: 15px;
    font-weight:bold ;
    font-size: 16px;
    border:none;
    border-radius: 10px;
    background: rgb(213, 180, 213);
    cursor: pointer;
}

.register-btn:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}

.register-message {
  margin-top: 15px;
  padding: 10px;
  border-radius: 6px;
  font-weight: bold;
  text-align: center;
}

.register-message.success {
  color: #155724;
  background-color: #d4edda;
  border: 1px solid #c3e6cb;
}

.register-message.error {
  color: #721c24;
  background-color: #f8d7da;
  border: 1px solid #f5c6cb;
}
</style>