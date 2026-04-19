import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import CreateUser from '@/pages/user/CreateUser.vue'
import Login from '@/pages/user/Login.vue'
import UseUserStore from '@/stores/user'
import AddNewUser from '@/pages/superAdmin/AddNewUser.vue'
import CreateDepartment from '@/pages/department/CreateDepartment.vue'
import AllDepartments from '@/pages/department/AllDepartments.vue'
import CreateRole from '@/pages/user/CreateRole.vue'
import AllUsers from '@/views/display/my users/All Users.vue'
import AllRoles from '@/pages/superAdmin/AllRoles.vue'
import AdminDashboard from '@/Dashboards/TheDashBoard.vue'
import CreatePatients from '@/pages/patients/CreatePatients.vue'
import AllPatients from '@/pages/patients/AllPatients.vue'
import CreateVisits from '@/pages/patients/Create Visits.vue'
import PatientDetails from '@/pages/patients/PatientDetails.vue'
import TheDashBoard from '@/Dashboards/TheDashBoard.vue'
import CreateProductCategory from '@/pages/products/CreateProductCategory.vue'
import AllCategories from '@/pages/products/AllCategories.vue'
import CreateProduct from '@/pages/products/CreateProduct.vue'
import AllProducts from '@/pages/products/AllProducts.vue'
import ProductDetails from '@/pages/products/ProductDetails.vue'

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
    //department routes
    {path:"/add/department",name:"add_department",component:CreateDepartment,meta:{requiresAuth:true,allowedRoles:["super_admin"]}},
    {path:"/all/departments",name:"all_departments",component:AllDepartments,meta:{requiresAuth:true}},

    //end of department routes
//patients
{path:'/add/patient',name:"add_patient",component:CreatePatients,meta:{requiresAuth:true}},
{path:'/index/patients',name:"all_patients",component:AllPatients,meta:{requiresAuth:true}},
{path:"/add/patient_visit",name:"add_patient_visit",component:CreateVisits,meta:{requiresAuth:true}},
{path:"/patient/details:id",name:"patient_details",component:PatientDetails,meta:{requiresAuth:true}},
//end of patient routes
    ///superAdmin routes
    {path:"/all/users",name:"all_users",component:AllUsers,meta:{requiresAuth:true,allowedRoles:["super_admin","admin"]}},
{path:'/add/role',name:"add_role",component:CreateRole,meta:{requiresAuth:true,allowedRoles:["super_admin"]} },
{path:'/index/roles',name:"show_roles",component:AllRoles,meta:{requiresAuth:true,allowedRoles:["super_admin"]} },
{path:"/add/category",name:"add_Category",component:CreateProductCategory,meta:{requiresAuth:true,allowedRoles:["super_admin"]} },
{path:"/all/categories",name:"all_categories",component:AllCategories,meta:{requiresAuth:true} },


//end of super admin routes
///products routes
{path:"/add/product",name:"add_product",component:CreateProduct,meta:{requiresAuth:true}},
{path:"/show/products",name:"all_products",component:AllProducts ,meta:{requiresAuth:true}},
{path:"/product/details/:id",name:"product_details",component:ProductDetails ,meta:{requiresAuth:true}},
//end of product routes

//admin routes
{path:"/dashboard",name:"dashboard",component:TheDashBoard,meta:{requiresAuth:true}},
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
router.beforeEach(async (to,from)=>{
  const myUser=UseUserStore()
   // 👇 ensure store is ready
  if (!myUser.initialized) {
    await myUser.init()
  }
  const mustLogin=to.meta.requiresAuth
  if(to.meta.public || to.name==="login")return true
  if (mustLogin && !myUser.is_logged_in) return {name:"login"}
  const requiredRoles=to.meta.allowedRoles
  if(requiredRoles){
    const hasAccess=myUser.hasAnyRole(requiredRoles)
     if(!hasAccess)  return{name:"home"}
    }
  return true
})
export default router
