import { pb } from "#lib/pocketbase.js"

export async function load(){

    const user = pb.authStore.record

    return { user }
}