import { goto } from "$app/navigation"
import { pb } from "#lib/pocketbase.js"

export async function load(){

    const userIsValid = pb.authStore.isValid

    if(!userIsValid){

        return goto("/login", { refreshAll: true })
    }

    const events = await pb.collection("events").getFullList({ sort: "-date"})

    return { events }
    
}