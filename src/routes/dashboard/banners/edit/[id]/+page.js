
import { redirect } from "@sveltejs/kit"
import { pb } from "#lib/pocketbase.js"

export async function load({ params }) {

    const id = params.id

    if (!pb.authStore.isValid) {
        redirect(303, "/login")
    }

    const [banners, bannerToEdit] = await Promise.all([
        pb.collection("banners").getFullList(),
        pb.collection("banners").getOne(id)
    ])

    return { banners, bannerToEdit }
}
