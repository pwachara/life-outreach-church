import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"

const userIsValid = pb.authStore.isValid

export async function load(){

    if(!userIsValid){

        return goto("/login", { invalidateAll: true })
    }

    return undefined
}