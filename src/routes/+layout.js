import { pb } from "#lib/pocketbase.js"

export const prerender = "auto"

export const ssr = false

export async function load(){

    const userIsValid = pb.authStore.isValid

    //const user = pb.authStore.model

    if(userIsValid){

        return { userIsValid }
    }

    return undefined

}
