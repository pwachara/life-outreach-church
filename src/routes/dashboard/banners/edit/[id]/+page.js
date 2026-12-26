import { goto } from "$app/navigation"
import { pb } from "#lib/pocketbase.js"

export async function load({ params }){

    const id = params.id

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){
        return goto("/login", { refreshAll: true })
    }

    const bannerToEdit = await pb.collection("banners").getOne(id)
    
    const banners = await pb.collection("banners").getFullList()

    return { banners, bannerToEdit }
    
}