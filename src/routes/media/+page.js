import { pb } from "$lib/pocketbase"

export async function load(){

    try {

        const videos = await pb.collection("videos").getFullList()

        return { videos }

    } catch (error) {

        return undefined
    }


}