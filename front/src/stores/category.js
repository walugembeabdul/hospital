import { defineStore } from "pinia";
import { toast } from "vue3-toastify";
import axiosClient from "./axios";
const UseCategoryStore = defineStore("category", {
    state: () => ({
        categories: [], 
        category: null
    }),
    actions: {
        //get all categories        
        async getCategories() {
            try {
                const resp = await axiosClient.get("/category/index")
                this.categories = resp.data.categories
            } catch (error) {
                const message = error.response.data.reason || error.response.data.error || error.response.data.message
                toast.error(message)
                throw message
            }   

        },
    
        //get category by id
        async getCategory(id) {
            try {
                const resp = await axiosClient.get(`/category/show/${id}`)
                this.category = resp.data.category
            } catch (error) {
                const message = error.response.data.reason || error.response.data.error || error.response.data.message
                toast.error(message)
                throw message
            }
        },
        //register category
        async AddNewCategory(form) {
            try {
                
                const resp = await axiosClient.post("/category/create", form)
                this.categories.push(resp.data)
                toast.success("Category added successfully")
                return resp.data
            } catch (error) {
                const message = error.response.data.reason || error.response.data.error || error.response.data.message
                toast.error(message)
                throw message
            }
    }
}
    })
export default UseCategoryStore
