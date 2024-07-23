import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"

export async function load(){

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){

        return goto("/login", { invalidateAll: true })
    }

    const activeBanner = (await pb.collection("banners").getFullList({ filter: 'active=true'})).at(0)

    console.log("THIS IS THE CURRENT ACTIVE BANNER FROM PAGEJS ", activeBanner)

    return { activeBanner }
}

