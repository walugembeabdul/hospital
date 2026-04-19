import { defineStore } from "pinia";
import { toast } from "vue3-toastify";
import axiosClient from "./axios";

const USeStatusStore=defineStore("myStatus",{
    state:()=>({
        UserStatuses:[],
        patientStatuses:[],
        productStatuses:[]

    }),
    actions:{
        //get all statuses
        async GetAllStatuses(){
            try {
                const resp=await axiosClient.get("/index/statuses")
                this.UserStatuses=resp.data.statuses
            
                return resp.data
                
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        },
        //get patient statuses
        async GetAllPatientsStatuses(){
            try {
                const resp=await axiosClient.get('/patient/statuses')
                this.patientStatuses=resp.data.statuses
                console.log(resp.data)
                return resp.data
            } catch (error) {
                  const message=error.response.data || error.response.message
                toast.error(message)
                throw message
            }
        },
         //get product statuses
   async GetProductStatuses(){
    const resp=await axiosClient.get("/product/statuses")
    this.productStatuses=resp.data.statuses
    return resp.data.statuses
    },

    }
})
export default USeStatusStore