import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"

export async function load(){

    let userIsValid = pb.authStore.isValid

    if(userIsValid){
       return goto("/dashboard", { invalidateAll: true })
    }

    return undefined
}

