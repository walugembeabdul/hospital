import { defineStore } from "pinia";
import axiosClient from "./axios";
import { toast } from "vue3-toastify";

const UseDepartmentStore=defineStore("myDepartment",{
    state:()=>({
        departments:[],
        department:null

    }),
    actions:{
        //add new department
        async AddNewDepartment(form){
            try {
                const resp=await axiosClient.post("/user/department/create",form)
                this.departments.push(resp.data)
                toast.success("department created successfully")
                return resp.data
                
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        },
        //get all departments
        async AllDepartments(){
            try {
                const resp=await axiosClient.get("/user/department/index")
                this.departments=resp.data.departments
                toast.success("departments retrieved successfully")
                console.log(resp.data)
                return resp.data
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        },
        //get department details
        async DepartmentDetails(id){
            try {
                const resp=await axiosClient.get(`/user/department/${id}`)
                this.department=resp.data.department
                toast.success("department details retrieved successfully")
                return resp.data
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        }
    }

})
export default UseDepartmentStore