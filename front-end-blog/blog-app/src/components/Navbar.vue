<template>
  <nav class="navbar">
    <div class="nav-left">
      <div class="logo">My Blog</div>
      
      <!-- Desktop Navigation -->
      <ul class="nav-links desktop-nav">
        <li>
          <router-link :to="{ path: '/' , hash: '#home' }">Home</router-link>
        </li>
        <li>
          <router-link :to="{ path: '/', hash: '#about' }">About</router-link>
        </li>
        <li>
          <router-link :to="{ path:'/' ,hash: '#contact'}">Contact</router-link>
        </li>
        <li><router-link to="/Blog">Blog</router-link></li>
      </ul>
    </div>

    <!-- Desktop Search -->
    <div class="nav-center desktop-search">
      <div class="search-box">
        <input
          type="text"
          v-model="searchQuery"
          placeholder="Search destination..."
          @keyup.enter="onSearch"
        />
        <span class="search-icon" @click="onSearch">
          <img :src="iconSearch">
        </span>
      </div>
    </div>

    <div class="nav-right">
      <!-- Language Toggle (Always visible) -->
      <button @click="toggleLanguage" class="lang-btn">
        <img :src="iconTranslate" alt="Translate Icon" />
      </button>
      <span class="lang-text">
        {{ language === 'en' ? 'EN' : 'TH' }}
      </span>

      <!-- Desktop Auth Buttons -->
      <div v-if="!decodedToken" class="auth-buttons desktop-auth">
        <router-link to="/Login">
          <button class="login-btn">Log in</button>
        </router-link>
        <router-link to="/Register">
          <button class="signup-btn">Sign Up</button>
        </router-link>
      </div>

      <!-- Desktop Profile Dropdown -->
      <div v-else class="desktop-profile">
        <div :class="['profile-dropdown', { open: showDropdown }]" @click="toggleDropdown">
          <div class="profile-info">
            <img :src="profileImageUrl" alt="Profile" class="profile-img" />
            <span class="profile-name">{{ username }}</span>
            <span class="dropdown-arrow">▼</span>
          </div>
  
          <div v-if="showDropdown" class="dropdown-menu">
            <router-link to="/profile" class="dropdown-item">Get Profile</router-link>
            <div @click="logout()" class="dropdown-item">Logout</div>
          </div>
        </div>
      </div>

      <!-- Mobile Hamburger Menu -->
      <div class="mobile-menu-toggle" @click="toggleMobileMenu">
        <div :class="['hamburger', { active: showMobileMenu }]">
          <span></span>
          <span></span>
          <span></span>
        </div>
      </div>
    </div>

    <!-- Mobile Menu Overlay -->
    <div v-if="showMobileMenu" class="mobile-menu-overlay" @click="closeMobileMenu">
      <div class="mobile-menu" @click.stop>
        <!-- Mobile Search -->
        <div class="mobile-search">
          <div class="search-box">
            <input
              type="text"
              v-model="searchQuery"
              placeholder="Search destination..."
              @keyup.enter="onSearchMobile"
            />
            <span class="search-icon" @click="onSearchMobile">
              <img :src="iconSearch">
            </span>
          </div>
        </div>

        <!-- Mobile Navigation Links -->
        <ul class="mobile-nav-links">
          <li>
            <router-link :to="{ path: '/' , hash: '#home' }" @click="closeMobileMenu">Home</router-link>
          </li>
          <li>
            <router-link :to="{ path: '/', hash: '#about' }" @click="closeMobileMenu">About</router-link>
          </li>
          <li>
            <router-link :to="{ path: '/', hash:'#contact' }" @click="closeMobileMenu">Contact</router-link>
          </li>
          <li>
            <router-link to="/Blog" @click="closeMobileMenu">Blog</router-link>
          </li>
        </ul>

        <!-- Mobile Auth Section -->
        <div class="mobile-auth">
          <div v-if="!decodedToken" class="mobile-auth-buttons">
            <router-link to="/Login" @click="closeMobileMenu">
              <button class="mobile-login-btn">Log in</button>
            </router-link>
            <router-link to="/Register" @click="closeMobileMenu">
              <button class="mobile-signup-btn">Sign Up</button>
            </router-link>
          </div>

          <div v-else class="mobile-profile">
            <div class="mobile-profile-info">
              <img :src="profileImageUrl" alt="Profile" class="mobile-profile-img" />
              <span class="mobile-profile-name">{{ username }}</span>
            </div>
            <div class="mobile-profile-actions">
              <router-link to="/profile" class="mobile-profile-link" @click="closeMobileMenu">
                Get Profile
              </router-link>
              <button @click="logout()" class="mobile-logout-btn">Logout</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </nav>
</template>

<script>
import Cookies from 'js-cookie';
import iconTranslate from '../assets/icons/icontranslate.png'
import iconSearch from '../assets/icons/iconsearch.png'
import { jwtDecode } from 'jwt-decode';
import axios from 'axios';
import { ref } from 'vue';
axios.defaults.withCredentials = true;

export default {
  name: 'Navbar',
  data() {
    return {
      decodedToken: null,
      username: null,
      profileImageUrl:'https://via.placeholder.com/40',
      showDropdown: false,
      showMobileMenu: false,
      message: null,
      language: 'en',
      iconTranslate,
      iconSearch,
      searchQuery: ''
    };
  },
  mounted() {
    const token = Cookies.get("token");
    if (token) {
      try {
        this.decodedToken = jwtDecode(token);
        this.loadProfile()
      } catch (err) {
        console.error("Token decode error:", err);
      }
    }
  },
  methods: {
    toggleDropdown() {
      this.showDropdown = !this.showDropdown;
    },
    toggleLanguage(){
      if (this.language == 'en'){
        this.language = 'th'
      } 
      else{
         this.language = 'en'
      }
    },
    toggleMobileMenu() {
      this.showMobileMenu = !this.showMobileMenu;
      // Prevent body scroll when menu is open
      if (this.showMobileMenu) {
        document.body.style.overflow = 'hidden';
      } else {
        document.body.style.overflow = 'auto';
      }
    },
    closeMobileMenu() {
      this.showMobileMenu = false;
      document.body.style.overflow = 'auto';
    },
    onSearch() {
      console.log('Desktop search:', this.searchQuery);
      // Add your search logic here
    },
    onSearchMobile() {
      console.log('Mobile search:', this.searchQuery);
      this.closeMobileMenu();
      // Add your search logic here
    },
    async logout() {
      const cf = window.confirm("Did you want to Logout?");
      try {
        if (cf) {
          const response = await axios.post(`http://localhost:3000/logout`);
          this.message = response.data.message;

          Cookies.remove("token");
          this.decodedToken = null;
          this.username = null;
          this.showDropdown = false;
          this.closeMobileMenu();

          if (this.$route.path == '/') {
            window.location.reload();
          } else {
            this.$router.replace("/login");
          }
        }
      } catch (err) {
        console.log(err);
      }
    },
    async loadProfile(){
      try{
        const response = await axios.get("http://localhost:3000/users/profile")
        console.log(response.data)
        this.username = response.data.data.username;
        this.profileImageUrl = `http://localhost:3000/${response.data.data.image_user}`
      }
      catch(err){
        console.log(err)
      }
    }
  },
  beforeUnmount() {
    // Clean up body overflow when component is destroyed
    document.body.style.overflow = 'auto';
  }
};
</script>

<style scoped>
.navbar {
  position: fixed;
  width: 100%;
  padding: 10px 20px;
  z-index: 1000;
  color: rgb(255, 255, 255);
  background: transparent; 
  display: flex;
  justify-content: space-between;
  align-items: center;
  text-align: center;
  box-sizing: border-box;
}

.logo {
  font-weight: bold;
  font-size: 1.5rem;
  color: white;
}

.nav-left {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 2rem;
  padding-left: 0;
}

.nav-links {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  gap: 1.5rem;
}

.nav-links li a {
  color: rgb(255, 255, 255);
  text-decoration: none;
  font-weight: 500;
  transition: color 0.3s ease;
}

.nav-links li a:hover {
  text-decoration: underline;
}

.nav-center {
  flex: 1;
  display: flex;
  justify-content: center;
  align-items: center;
}

.nav-right {
  flex: 1;
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 10px;
}

.login-btn,
.signup-btn {
  font-weight: bold;
  color: white;
  border: none;
  padding: 15px 20px;
  background: transparent;
  border-radius: 10px;
  transition: background 0.3s ease, color 0.3s ease;
  cursor: pointer;
}

.login-btn:hover,
.signup-btn:hover {
  background: white;
  color: black;
}

.profile-dropdown {
  position: relative;
  display: inline-block;
  cursor: pointer;
  text-align: right;
}

.profile-info {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.profile-img {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
  border: 2px solid #fff;
}

.profile-name {
  font-weight: bold;
  color: rgb(248, 248, 248);
}

.dropdown-arrow {
  font-size: 0.8rem;
  margin-left: 5px;
  color: white;
  transition: transform 0.2s;
}

.profile-dropdown.open .dropdown-arrow {
  transform: rotate(180deg);
}

.dropdown-menu {
  position: absolute;
  right: 0;
  margin-top: 0.5rem;
  background: white;
  color: black;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.2);
  min-width: 150px;
  z-index: 100;
}

.dropdown-item {
  padding: 10px 15px;
  text-align: left;
  text-decoration: none;
  color: black;
  display: block;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.dropdown-item:hover {
  background-color: #f0f0f0;
}

.lang-btn {
  background: white;
  color: white;
  border: 1px solid white;
  border-radius: 20px;
  padding: 5px 10px;
  font-weight: bold;
  cursor: pointer;
  transition: all 0.3s ease;
}

.lang-btn:hover {
  background: rgba(255, 255, 255, 0.9);
}

.lang-btn img {
  width: 20px;
  height: 20px;
}

.lang-text {
  margin-right: 10px;
  min-width: 30px;
  text-align: center;
  display: inline-block;
  font-weight: bold;
}

.auth-buttons {
  display: flex;
  gap: 10px;
}

.search-box {
  position: relative;
  width: 300px;
}

.search-box input {
  width: 100%;
  padding: 12px 40px 12px 15px;
  border-radius: 10px; /* มุมมนมาก */
  border: 1px solid rgba(255, 255, 255, 0.5); /* เส้นขอบขาวบาง */
  background: rgba(255, 255, 255, 0.1); /* ฟ้าหม่นโปร่งใส */
  color: white;
  font-size: 0.9rem;
  outline: none;
  backdrop-filter: blur(4px); /* ทำให้โปร่งใสแบบแก้ว */
}

.search-box input::placeholder {
  color: rgba(255, 255, 255, 0.7); 
}

.search-icon {
  position: absolute;
  right: -30px;
  top: 50%;
  transform: translateY(-50%);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: auto;
}

.search-icon img {
  width: 18px;
  height: 18px;
  filter: brightness(0) invert(1);
  opacity: 0.8;
}

/* Mobile Menu Toggle */
.mobile-menu-toggle {
  display: none;
  cursor: pointer;
  z-index: 1001;
}

.hamburger {
  width: 25px;
  height: 20px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  cursor: pointer;
}

.hamburger span {
  display: block;
  height: 3px;
  width: 100%;
  background-color: white;
  border-radius: 2px;
  transition: all 0.3s ease;
}

.hamburger.active span:nth-child(1) {
  transform: rotate(45deg) translate(6px, 6px);
}

.hamburger.active span:nth-child(2) {
  opacity: 0;
}

.hamburger.active span:nth-child(3) {
  transform: rotate(-45deg) translate(6px, -6px);
}

/* Mobile Menu Overlay */
.mobile-menu-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  z-index: 999;
  display: none;
}

.mobile-menu {
  position: fixed;
  top: 0;
  right: 0;
  width: 80%;
  max-width: 400px;
  height: 100%;
  background: rgba(51, 51, 51, 0.95);
  backdrop-filter: blur(10px);
  padding: 80px 30px 30px;
  overflow-y: auto;
  box-sizing: border-box;
}

.mobile-search {
  margin-bottom: 30px;
}

.mobile-search .search-box {
  width: 100%;
}

.mobile-search .search-box input {
  width: 100%;
  padding: 15px;
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.3);
  background: rgba(255, 255, 255, 0.1);
  color: white;
  font-size: 16px;
  outline: none;
}

.mobile-search .search-icon {
  right: 15px;
}

.mobile-nav-links {
  list-style: none;
  padding: 0;
  margin: 0 0 30px 0;
}

.mobile-nav-links li {
  margin-bottom: 20px;
}

.mobile-nav-links li a {
  color: white;
  text-decoration: none;
  font-size: 18px;
  font-weight: 500;
  display: block;
  padding: 10px 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  transition: color 0.3s ease;
}

.mobile-nav-links li a:hover {
  color: #ccc;
}

.mobile-auth {
  border-top: 1px solid rgba(255, 255, 255, 0.2);
  padding-top: 20px;
}

.mobile-auth-buttons {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.mobile-login-btn,
.mobile-signup-btn {
  width: 100%;
  padding: 15px;
  border: 1px solid white;
  background: transparent;
  color: white;
  border-radius: 10px;
  font-size: 16px;
  font-weight: bold;
  cursor: pointer;
  transition: all 0.3s ease;
}

.mobile-login-btn:hover,
.mobile-signup-btn:hover {
  background: white;
  color: black;
}

.mobile-profile {
  text-align: center;
}

.mobile-profile-info {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-bottom: 20px;
  padding: 15px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 10px;
}

.mobile-profile-img {
  width: 50px;
  height: 50px;
  border-radius: 50%;
  object-fit: cover;
  border: 2px solid #fff;
}

.mobile-profile-name {
  font-weight: bold;
  color: white;
  font-size: 18px;
}

.mobile-profile-actions {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.mobile-profile-link {
  color: white;
  text-decoration: none;
  padding: 12px;
  border: 1px solid rgba(255, 255, 255, 0.3);
  border-radius: 8px;
  transition: all 0.3s ease;
}

.mobile-profile-link:hover {
  background: rgba(255, 255, 255, 0.1);
}

.mobile-logout-btn {
  padding: 12px;
  background: rgba(255, 59, 59, 0.8);
  color: white;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  font-weight: bold;
  transition: all 0.3s ease;
}

.mobile-logout-btn:hover {
  background: rgba(255, 59, 59, 1);
}

/* Responsive Design */
@media (max-width: 1024px) {
  .search-box {
    width: 250px;
  }
}

@media (max-width: 768px) {
  .navbar {
    padding: 10px 15px;
  }
  
  .nav-left {
    gap: 1rem;
  }
  
  .logo {
    font-size: 1.3rem;
  }
  
  .desktop-nav,
  .desktop-search,
  .desktop-auth,
  .desktop-profile {
    display: none;
  }
  
  .mobile-menu-toggle {
    display: block;
  }
  
  .mobile-menu-overlay {
    display: block;
  }
  
  .lang-text {
    margin-right: 15px;
  }

  .mobile-search .search-box input{
    width: 300px;
  }
}

@media (max-width: 600px) {
  .navbar {
    padding: 8px 10px;
  }
  
  .logo {
    font-size: 1.2rem;
  }
  
  .lang-btn {
    padding: 4px 8px;
  }
  
  .lang-btn img {
    width: 18px;
    height: 18px;
  }
  
  .lang-text {
    font-size: 14px;
    margin-right: 10px;
  }
  
  .mobile-menu {
    width: 90%;
    padding: 70px 20px 20px;
  }
  
  .mobile-nav-links li a {
    font-size: 16px;
  }

  .mobile-search .search-box input{
    width: 300px; 
  }

@media (max-width: 376px) {
  .mobile-search .search-box input{
    width: 270px; 
  }
}

@media (max-width: 321px) {
  .mobile-search .search-box input{
    width: 220px; 
  }
}

}</style>