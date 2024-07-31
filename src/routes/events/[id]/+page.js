import { pb } from '$lib/pocketbase.js'

export async function load({ params }) {

	let { id } = params

	try {
		const event = await pb.collection('events').getOne(id)

		return { event }

	} catch (error) {
		return { error } 
	}

}
