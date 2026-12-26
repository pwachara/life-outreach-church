import { goto } from "$app/navigation"
import { pb } from "#lib/pocketbase.js"

export async function load(){

    let userIsValid = pb.authStore.isValid

    if(userIsValid){
       return goto("/dashboard", { refreshAll: true })
    }

    return undefined
}

