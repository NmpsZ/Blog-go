import { createRouter, createWebHistory } from 'vue-router'
import Home from '../pages/Home.vue'
import Test from '../pages/Test.vue'
import Register from '../pages/Register.vue'
import Login from '../pages/Login.vue'
import Addblog from '../pages/Addblog.vue'
import Profile from '../pages/Profile.vue'
import EditProfile from '../pages/EditProfile.vue'
import ManageBlog from '../pages/manageBlog.vue'
import Editblog from '../pages/Editblog.vue'

const routes = [
  { path: '/', name: 'Home', component: Home },  // <-- ใช้ที่นี่
  { path: '/Test' , name: 'Test', component: Test},
  { path: '/Register' ,name: 'Register' ,component: Register},
  { path: '/Login' ,name: 'Login' , component:Login},
  // { path: '/Addblog' ,name: 'Addblog' , component:Addblog},
  { path: '/Profile' ,name: 'Profile' ,component:Profile},
  { path: '/EditProfile',name: 'EditProfile',component:EditProfile},
  {
  path: '/Blog',
  component: ManageBlog,  // <-- มี Sidebar อยู่ในนี้
  children: [
    {
      path: '',  // /Blog/view
      name: 'viewBlog',
      component: () => import('../pages/viewBlog.vue'),
    },
    {
      path: 'add',
      name: 'AddBlog',
      component: () => import('../pages/Addblog.vue'),
    },
    {
      path: 'edit',
      name: 'EditBlog',
      component: () => Editblog
    },
  ],
}

]

const router = createRouter({
    history:createWebHistory(import.meta.env.BASE_URL),routes

})

export default router