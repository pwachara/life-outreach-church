import { goto } from "$app/navigation"
import { pb } from "#lib/pocketbase.js"

export async function load(){

    const user = pb.authStore.record

    try {
        if(user){
            return { user }
        }
    } catch (error) {
        return goto("/login", { refreshAll: true })
    }
}