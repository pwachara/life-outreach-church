import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"

export async function load({ params }){

    const id = params.id

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){
        return goto("/login", { invalidateAll: true })
    }

    const bannerToEdit = await pb.collection("banners").getOne(id)
    
    const banners = await pb.collection("banners").getFullList()

    return { banners, bannerToEdit }
    
}