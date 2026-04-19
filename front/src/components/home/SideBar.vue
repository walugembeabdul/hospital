<template>
  <aside class="w-64 bg-violet-700 text-white flex flex-col fixed left-0 top-16 bottom-0 overflow-y-auto">
    <div class="p-4 border-b border-white/20">
      <h2 class="text-lg font-semibold">Menu</h2>
    </div>

    <nav class="flex-1 p-3">
      <ul class="space-y-1">
        <template v-for="item in filteredMenu" :key="item.title">
          <li v-if="item.children">
            <details class="group [&_summary::-webkit-details-marker]:hidden">
              <summary class="block px-3 py-2 rounded hover:bg-teal-800 transition">
               {{ item.title }}
                <span class="shrink-0 transition-transform duration-300 group-open:rotate-180" 
                :class="item.icon"></span>
              </summary>
              <ul class="mt-2 space-y-1 px-4">
                <li v-for="child in item.children" :key="child.title">
                  <RouterLink
                    v-if="!child.hidden"
                    :to="child.to"
                    active-class="active"
                    class="block px-3 py-2 rounded hover:bg-teal-800 transition"
                  >
                    <span v-if="child.icon" :class="child.icon + ' me-2'"></span>
                    {{ child.title }}
                  </RouterLink>
                </li>
              </ul>
            </details>
          </li>
        </template>

        <!-- Unauthenticated User -->
        <li v-if="!myUser.is_logged_in">
          <p class="px-3 py-2">
            Please <RouterLink to="/login" class="underline">Login</RouterLink>
          </p>
        </li>
      </ul>
    </nav>

    <!-- <div class="border-t border-white/20 p-4">
      <UserProfile />
    </div> -->
  </aside>
</template>

<script setup>
import UseUserStore from '@/stores/user';
import { computed } from 'vue';
// import UserProfile from './UserProfile.vue';
// import MyButtons from '@/pages/MyButtons.vue';

import { RouterLink } from 'vue-router';
const myUser=UseUserStore()

// Define menu items for each role
const menuItems = [
  {
    roles: ['admin',"super_admin"],
    title: 'Users',
    size: 'md',
    color: 'primary',
    icon: 'pi pi-users',
    children: [
      { title: 'My Users', to: '/all/users', icon: 'pi pi-user' },
      { title: 'Add User', to: '/add/user', icon: 'pi pi-user-plus' },
      {title:"Add Role",to:"/add/role"},
      {title:" Roles",to:"/index/roles"},
    ]
  },
{
     roles: ['super_admin'],
     title: 'Hospital Departments',
     size: 'md',
     color: 'primary',
     icon: 'pi pi-shopping-bag',
     children: [
       { title: 'All Departments', to: '/all/departments', icon: 'pi pi-chart-bar' },
       { title: 'Add Department', to: '/add/department', icon: 'pi pi-plus' },
      
     ]
},
   {
     roles: ['admin', 'pharmacist',"super_admin","nurse"],
     title: 'Patients',
     size: 'md',
     color: 'primary',
     icon: 'pi pi-tags',
     children: [
       { title: 'Register Patient', to: '/add/patient', icon: 'pi pi-plus' },
       { title: 'All Patients', to: '/index/patients', icon: 'pi pi-eye' },
       { title: 'Create Visit', to: '/add/patient_visit', icon: 'pi pi-eye' },
     ]
   },
   {
     roles: ['super_admin','admin'],
     title: 'Products',
     size: 'md',
     color: 'primary',
     icon: 'pi pi-box',
     children: [
       { title: 'Add Products', to: '/add/product', icon: 'pi pi-plus' },
       { title: 'View Products', to: '/show/products', icon: 'pi pi-eye' },
       {title:'Add Product Category',to:'/add/category'}
     ]
   },
//   {
//     roles:['admin','pharmacist','inventory','cashier','customer'],
//     title:'Orders',
//     size:'md',
//     icon:'pi pi-list',
//     children:[
//       {title:'All Orders',to: '/all_orders',icon:'pi pi-table',hidden:myuser?.is_deliver },
//       // {title:'Completed Orders',to: '/completed_orders',icon:'pi pi-table',hidden:myuser?.is_deliver},
//       // {title:'Pending Orders',to: '/pending_orders',icon:'pi pi-table',hidden:myuser?.is_deliver}
//     ]
//   },
//   {
//     roles:['admin','delivery','cashier','inventory','customer','pharmacist'],
//     title:'Settings',
//     icon:'pi pi-gear',
//     children:[
//       {title:'Add Dp',to:'/upload_profile_pic'},
//       {title:'Profile',to:`/single_user/${myuser?.user?.id}`}
//     ]

//   }
  
];

// Filter menu by role
const filteredMenu = computed(() =>
  menuItems.filter(item  => myUser.hasAnyRole(item.roles)))
;
</script>
