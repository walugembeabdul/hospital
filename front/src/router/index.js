import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import CreateUser from '@/pages/user/CreateUser.vue'
import Login from '@/pages/user/Login.vue'
import SuperAdmin from '@/Dashboards/SuperAdmin.vue'
import UseUserStore from '@/stores/user'
import AddNewUser from '@/pages/superAdmin/AddNewUser.vue'
import CreateDepartment from '@/pages/department/CreateDepartment.vue'
import AllDepartments from '@/pages/department/AllDepartments.vue'
import CreateRole from '@/pages/user/CreateRole.vue'
import AllUsers from '@/views/display/my users/All Users.vue'
import AllRoles from '@/pages/superAdmin/AllRoles.vue'
import AdminDashboard from '@/Dashboards/AdminDashboard.vue'
import CreatePatients from '@/pages/patients/CreatePatients.vue'
import AllPatients from '@/pages/patients/AllPatients.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
    },
    {path:"/register",name:"register",component:CreateUser},
    {path:"/add/user",name:"add_user",component:AddNewUser,meta:{requiresAuth:true,allowedRoles:['super_admin','admin']}},
    {path:"/login",name:"login",component:Login},
    //dashboard
    {path:'/super_admin',name:"super_admin",component:SuperAdmin ,meta:{requiresAuth:true,allowedRoles:["super_admin"]}},
    //department routes
    {path:"/add/department",name:"add_department",component:CreateDepartment,meta:{requiresAuth:true,allowedRoles:["super_admin"]}},
    {path:"/all/departments",name:"all_departments",component:AllDepartments,meta:{requiresAuth:true}},

    //end of department routes
//patients
{path:'/add/patient',name:"add_patient",component:CreatePatients,meta:{requiresAuth:true}},
{path:'/index/patients',name:"all_patients",component:AllPatients,meta:{requiresAuth:true}},
//end of patient routes
    ///superadmin routes
    {path:"/all/users",name:"all_users",component:AllUsers,meta:{requiresAuth:true,allowedRoles:["super_admin","admin"]}},
{path:'/add/role',name:"add_role",component:CreateRole,meta:{requiresAuth:true,allowedRoles:["super_admin"]} },
{path:'/index/roles',name:"show_roles",component:AllRoles,meta:{requiresAuth:true,allowedRoles:["super_admin"]} },
//end of super admin routes

//admin routes
{path:"/admin",name:"admin",component:AdminDashboard,meta:{requiresAuth:true,allowedRoles:["admin"]}},
//end of admin routes
    {
      path: '/about',
      name: 'about',
      // route level code-splitting
      // this generates a separate chunk (About.[hash].js) for this route
      // which is lazy-loaded when the route is visited.
      component: () => import('../views/AboutView.vue'),
    },
  ],
})
router.beforeEach((to,from)=>{
  const myUser=UseUserStore()
  const mustLogin=to.meta.requiresAuth
  if(to.meta.public || to.name==="login")return true
  if (mustLogin && !myUser.is_logged_in) return {name:"login"}
  const requiredRoles=to.meta.allowedRoles
  if(requiredRoles){
    const hasAcces=myUser.hasAnyRole(requiredRoles)
     if(!hasAcces)  return{name:"home"}
    }
  return true
})
export default router
