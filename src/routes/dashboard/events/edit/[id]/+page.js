import { goto } from "$app/navigation"
import { pb } from "$lib/pocketbase"
import dayjs from "dayjs"


export async function load({ params }){

    const id = params.id
    
    const userIsValid = pb.authStore.isValid

    if(!userIsValid){
        return goto("/login", { invalidateAll: true })
    }

    let event = await pb.collection("events").getOne(id)

    event.date = dayjs(event.date).format("YYYY-MM-DD")

    return { event }
    
}