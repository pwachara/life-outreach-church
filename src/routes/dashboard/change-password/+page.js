import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"

export async function load(){

    const user = pb.authStore.model

    try {
        if(user){
            return { user }
        }
    } catch (error) {
        return goto("/login", { invalidateAll: true })
    }
}