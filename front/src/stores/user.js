import {defineStore} from "pinia";
import axiosClient from "@/stores/axios.js";
import {toast} from "vue3-toastify";
const UseUserStore=defineStore("myUser",{
    state:()=>({
        users:[],
        authUser:JSON.parse(localStorage.getItem("authUser"))|| null,
        user:null,
        token:localStorage.getItem("token") || null,
        query:null,
        initialized:false
    }),
    getters:{
is_logged_in:(state)=>!!state.token,
role:(state)=>state.authUser ? state.authUser.role_name : null,
hasRole:(state)=>(role)=>{
    return state.authUser && state.authUser.role_name === role
},
hasAnyRole: (state) => (roles) => {
  if (!state.authUser || !state.authUser.role_name) return false
  return roles.includes(state.authUser.role_name)
}


    },
    actions:{
//add new user =>normal user registration
async CreateNewUser(form){
    try{
        const resp=await axiosClient.post("/create/user",form)
        this.users.push(resp.data)
        toast.success("user created successfully")
            return resp.data
    }
    catch (error){
        if (error){
            console.error(error.response.data)
            throw error.response.data
        }else{
            console.error(error.response.message)
            throw error
        }
    }
},
   
//admin/super admin route for registering users
async RegisterNewUser(form){
    try{
        const resp=await axiosClient.post("/user/admin/register",form)
        this.users.push(resp.data)
        toast.success("new user created successfully by the admin")
        console.log("submited user details",resp.data)
        return resp.data

    }
    catch (error){
        if (error){
            const message=error.response.data.error || error.response.data.reason || error.response.data.message || "An error occurred"
            console.error(message)
            toast.error(message)
            throw message
        }else{
            console.error(error.response.message)
            throw error
        }
    }
},
//user login
async SignInUser(form){
    try {
        const resp= await  axiosClient.post("/login/user",form)
        this.token=resp.data.token
        this.authUser=resp.data.user
        localStorage.setItem("token",this.token)
        localStorage.setItem("authUser",JSON.stringify(this.authUser))

        toast.success("login in was successful")
        console.log(resp.data)
        return resp.data
    }
    catch (error){
        if (error){
            console.error(error.response.data)
            throw error.response.data
        }else{
            console.error(error.response.message)
            throw error
        }
    }
},
        //logout
        async SignOutUser(){
    try{
        this.authUser=null
        this.token=null
        localStorage.removeItem("token")
        localStorage.removeItem("authUser")
        toast.success("you have successfully logged out")
    }
    catch (error){

    }
        },


        //get all users
        async GetAllUsers(query){
            try {
                const resp=await axiosClient.get("/user/index/users", { params: query })
                this.users=resp.data.users
                toast.success("users retrieved successfully")
                console.log(resp.data)
                return resp.data
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        },
        //get user details
        async GetUserDetails(id){
            try {
                const res=await axiosClient.get(`/show/user/${id}`)
                this.user=res.data.user
                toast.success("user details retrieved successfully")
                return res.data
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        },
        async SearchUsers(query){
            try {
                await this.GetAllUsers(query)
                this.query=query
            } catch (error) {
                 
            }
        },
        async init() {
  this.token = localStorage.getItem("token")
  this.authUser = JSON.parse(localStorage.getItem("authUser"))
  this.initialized = true
}
    }
});
export default UseUserStore