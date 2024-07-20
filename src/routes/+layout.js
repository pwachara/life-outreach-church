import { pb } from "$lib/pocketbase"

export const prerender = "auto"

export const ssr = false

export async function load(){

    const userIsValid = pb.authStore.isValid

    if(userIsValid){

        return { userIsValid }
    }

    return undefined

}
