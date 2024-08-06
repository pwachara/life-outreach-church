import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"

export async function load(){

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){

        return goto("/login", { invalidateAll: true })
    }

    const banners = await pb.collection("banners").getFullList({ sort: "-created"})

    return { banners }
    
}