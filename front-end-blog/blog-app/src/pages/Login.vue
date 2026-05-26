<template>
    <div class="login-container">
        <div class="login-box">
        <div class="login-image">
            <img src="../assets/pic/register-img.gif" alt="Register image" />
        </div>
        <div class="login-form">
            <form @submit.prevent="handlerLogin()">
            <h1>Login</h1>
            <div class="form-group">
            <input type="text" placeholder="Email" v-model="email"/>
            <input type="password" placeholder="Password" v-model="password" />
            <button class="login-btn">Login</button>
            </div>
            <div v-if="message" class="login-message" :class="{ success: isLogin, error: !isLogin }">
                {{ message }}
            </div>
            </form>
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
    name:"Login",
    data(){
        return{
            email:null,
            password:null,
            isLogin:null,
            message:null,
            token: null,
            decodedToken: null
        }
    },

    mounted(){
        this.getCookie()
    },

    methods:{
        async handlerLogin(){
            let users = {
                email:this.email,
                password:this.password
            }

            try{
                const response = await axios.post(`http://localhost:3000/auth/login`,users)
                this.isLogin = response.data.isLogin
                this.message = response.data.message
                console.log("data :",response.data)

                if (this.isLogin){
                    Cookies.set("token",response.data.token)
                    this.$router.push('/')    
                }

            }
            catch(err){
              if (err.response && err.response.data) {
                this.isLogin = false
                this.message = err.response.data.message || "Registration failed"
              } else {
                    this.message = "An error occurred"
              }
              console.log(err)
            }
        },

        getCookie(){
            try{
                this.token = Cookies.get("token")
                console.log("token :",this.token)
                if (this.token) {
                    this.decodedToken = jwtDecode(this.token);
                    console.log("token:",this.decodedToken);
                }
            }
            catch(err) {
                console.error(`fail decode token ${err}`);
            }
        }

    }
}
</script>

<style scoped>

.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  background: #f9f9f9;
}

.login-box {
  display: flex;
  width: 1000px;
  height: 500px;
  box-shadow: 0 0 10px rgba(0, 0, 0, 0.1);
  border-radius: 10px;
  overflow: hidden;
  background: #fff;
}

.login-image {
  flex: 1;
  background: #eee;
}

.login-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.login-form {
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

.login-btn{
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

.login-message {
  margin-top: 15px;
  padding: 10px;
  border-radius: 6px;
  font-weight: bold;
  text-align: center;
}

.login-message.success {
  color: #155724;
  background-color: #d4edda;
  border: 1px solid #c3e6cb;
}

.login-message.error {
  color: #721c24;
  background-color: #f8d7da;
  border: 1px solid #f5c6cb;
}
</style>