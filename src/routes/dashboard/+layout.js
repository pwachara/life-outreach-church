import { pb } from "$lib/pocketbase"

export async function load(){

    const user = pb.authStore.model

    return { user }
}