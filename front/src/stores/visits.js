import { defineStore } from "pinia";
import { toast } from "vue3-toastify";
import axiosClient from "./axios";

const useVisitsStore=defineStore("MyVisits",{
    state:()=>({
        Visits:[],
        visit:""
    }),
    actions:{
        //add visit to the list of visits
async AddNewVisit(form){
    try {
        const resp =await axiosClient.post("/visit/create",form)
        this.Visits.push(resp.data)
        toast.success("Visit added successfully")
        return resp.data
    } catch (error) {
        const message=error.response.data.reason || error.response.data.error || error.response.message
        toast.error(message)
        throw error
    }
},
        //get all visits
async GetAllVisits(){
    try {
        const resp=await axiosClient.get("/visit/index")
        this.Visits=resp.data.Visits
        console.log(resp.data)
        return resp.data
    } catch (error) {
        const message=error.response.data || error.response.message
        toast.error(message)
        throw error
    }
},
        //get visit details
async GetVisitDetails(id){
    try {
        const resp=await axiosClient.get(`/visit/show/${id}`)
        this.visit=resp.data.visit
        console.log(resp.data)
        return resp.data
    } catch (error) {
        const message=error.response.data || error.response.message
        toast.error(message)
        throw error
    }
},
//get a visit with patient info
async GetVisitInfo(id){
    try {
        const resp= await axiosClient.get(`/visit/show/visit_details/${id}/info`)
        this.Visits=resp.data.visitInfo
        console.log(resp.data)
        return resp.data
        
    } catch (error) {
        const message=error.response.data.reason || error.response.data.message || error.response.data.err
        toast.error(message)
    }
}
}
})
export default useVisitsStore