import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"

export async function load(){

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){

        return goto("/login", { invalidateAll: true })
    }

    const events = await pb.collection("events").getFullList({ sort: "created"})

    return { events }
    
}