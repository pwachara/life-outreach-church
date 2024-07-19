import { pb } from '$lib/pocketbase.js';

export async function load({ params }) {

	console.log("PARAMS ARE ", params)

	let eventId = params.id;

	const event = await pb.collection('events').getOne(eventId);

	return { event };
}
