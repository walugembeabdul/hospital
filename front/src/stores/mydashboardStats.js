import { defineStore } from "pinia";
import { toast } from "vue3-toastify";
import axiosClient from "./axios";
const UseDashBoardStatsStore=defineStore("mydashBoards",{
    state:()=>({
        stats:{
            TotalUsers:0,
            TotalPatients:0,
            TotalCompletedPrescriptions:0,
            TotalPendingPrescriptions:0,
            TodayVisits:0,
            TotalPrescriptions:0,
           TotalDepartments    :0,
            TotalDoctors  :0,
            TotalPatientVisits:0,

        }
    }),
    getters:{},
    actions:{
        async fetchStats(){
            try {
                const resp=await axiosClient.get("/dashboard/index")
                this.stats=resp.data.stats
                console.log("fetched dashboard stats",this.stats)
return resp.data
            } catch (error) {
                const message=error.response.data.error || error.response.data.reason || error.response.data.message || "An error occurred while fetching dashboard stats"
                toast.error(message)
                throw message
            }
    },}
})
export default UseDashBoardStatsStore
