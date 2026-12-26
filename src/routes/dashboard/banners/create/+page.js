import { goto } from "$app/navigation"
import { pb } from "#lib/pocketbase.js"

export async function load(){

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){

        return goto("/login", { refreshAll: true })
    }

    const activeBanner = (await pb.collection("banners").getFullList({ filter: 'active=true'})).at(0)

    return { activeBanner }
}

