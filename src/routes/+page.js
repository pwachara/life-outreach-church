import { pb } from '$lib/pocketbase.js';

export async function load() {
	const banner = (await pb.collection('banners').getFullList({ filter: 'active=true' })).at(0);

	const events = (await pb.collection('events').getFullList({ sort: '-date' })).slice(0, 5);

	if (banner) {
		return { banner, events };
	}

	return { events };
}
