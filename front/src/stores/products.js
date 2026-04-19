import { defineStore } from "pinia";
import { toast } from "vue3-toastify";
import axiosClient from "./axios";
const useProductsStore = defineStore("products", {
    state: () => ({
products:[],

product:null
    }),
    actions: {
//register product
async AddNewProduct(form){
    
    try {
        const resp=await axiosClient.post("/product/create",form)
    this.products.push(resp.data)
    toast.success("Product added successfully")
    return resp.data
    } catch (error) {
        const message = error.response.data.reason || error.response.data.error || error.response.data.message 
        toast.error(message)
        throw message
}
    },
//get all products
async getProducts(){
    try {
        const resp=await axiosClient.get("/product/index")
        this.products=resp.data.products
        console.log(resp.data)
    } catch (error) {
        const message = error.response.data.reason || error.response.data.error || error.response.data.message 
        toast.error(message)
        throw message
    }
},
//get product by id
async GetProductDetails(id){
    try {
        const resp=await axiosClient.get(`/product/show/${id}`)
        this.product=resp.data.product
        console.log(resp.data)
    } catch (error) {
         const message = error.response.data.reason || error.response.data.error || error.response.data.message 
        toast.error(message)
        throw message
    }
    },
}
   
})
export default useProductsStore
