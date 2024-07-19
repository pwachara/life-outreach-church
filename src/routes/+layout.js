import { pb } from "$lib/pocketbase"

export const prerender = "auto";

export const ssr = false;

export async function load(){

    const userIsValid = pb.authStore.isValid

    const user = pb.authStore.model

    if(userIsValid){

        return { userIsValid, user }
    }

    return undefined
    
}
