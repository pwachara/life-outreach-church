import { pb } from "#lib/pocketbase.js"

export async function load(){

    try {

        const videos = await pb.collection("videos").getFullList({ sort: '-date'})

        return { videos }

    } catch (error) {

        return undefined
    }


}