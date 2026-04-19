import axios from "axios";
import { defineStore } from "pinia";
import axiosClient from "./axios";
import { toast } from "vue3-toastify";
const UseRoleStore=defineStore("myRoles",{
    state:()=>({
        roles:[],
        role:null
    }),
    actions:{
        //add new role
        async AddNewRole(form){
            try {
                const resp=await axiosClient.post("role/create",form)
                this.roles.push(resp.data)
                toast.success("role created successfully")
                return resp.data
            } catch (error) {
                const message=error.response.data.error || error.response.message || error.response.data.Reason                   
                             toast.error(message)
                                throw message
            }
        },
        //get all roles
        async AllRoles(){
            try {
                const resp =await axiosClient.get("/role/index")
                this.roles = resp.data.roles
                return resp.data
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        },

        //get role details
        async GetRoleDetails(id){
            try {
                const resp =await axiosClient.get(`/role/show/${id}`)
                this.role = resp.data.role
                return resp.data
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        } 
    }
})
export default UseRoleStore