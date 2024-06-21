import { pb } from "$lib/pocketbase.js"

export async function load(){

    const banner = (await pb.collection("banners").getFullList({filter:'active=true'})).at(0)

    if(banner){
        console.log("The Banner for the website is ", banner)
        return { banner }
    }

    return null
}