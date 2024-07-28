import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"

export async function load(){

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){

        return goto("/login", { invalidateAll: true })
    }

    try {

        const videos = await pb.collection("videos").getFullList({ sort: '-date'})

        return { videos }

    } catch (error) {

        return undefined
    }


}