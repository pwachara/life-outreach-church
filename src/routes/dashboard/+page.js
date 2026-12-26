import { goto } from "$app/navigation"
import { pb } from "#lib/pocketbase.js"

const userIsValid = pb.authStore.isValid

const user = pb.authStore.record

export async function load(){

    if(!userIsValid){

        return goto("/login", { refreshAll: true })
    }

    return { user }
}