import { defineStore } from "pinia";
import axiosClient from "./axios";
import { toast } from "vue3-toastify";

const UsePatientStore=defineStore("myPatient",{
    state:()=>({
        patients:[],
        patient:""
    }),
    actions:{
        //add new patient
        async AddNewPatient(form){
            try {
                const resp=await axiosClient.post('/patient/create',form)
                this.patients.push(resp.data)
                toast.success("new patient captured")
                return resp.data
            } catch (error) {
                const message=error.response.data || error.response.message
                toast.error(message)
                throw (message)
            }
        },
        //getall patients
        async GetAllPatients(){
            try {
                const resp=await axiosClient.get("/patient/index")
                this.patients=resp.data.patients
                console.log(resp.data)
                return resp.data
            } catch (error) {
                 const message=error.response.data || error.response.message
                toast.error(message)
                throw (message)
            }
        },
        //get poatient details
        async GetPatientDetails(id){
            try {
                const resp=await axiosClient.get(`/patient/show/${id}`)
                this.patient=resp.data.patient
                console.log(resp.data)
                return (resp.data)
                
            } catch (error) {
                 const message=error.response.data || error.response.message
                toast.error(message)
                throw (message)
            }
        }
    }

})
export default UsePatientStore
