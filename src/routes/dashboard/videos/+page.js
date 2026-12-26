import { goto } from "$app/navigation"
import { pb } from "#lib/pocketbase.js"

export async function load(){

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){

        return goto("/login", { refreshAll: true })
    }

    try {

        const videos = await pb.collection("videos").getFullList({ sort: '-date'})

        return { videos }

    } catch (error) {

        return undefined
    }


}