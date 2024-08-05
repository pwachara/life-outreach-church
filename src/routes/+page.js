import { goto } from "$app/navigation";
import { pb } from "$lib/pocketbase";


export async function load(){

    const banner = (await pb.collection('banners').getFullList({ filter: 'active=true' })).at(0);

	const events = (await pb.collection('events').getFullList({ sort: '-date' })).slice(0, 5);
	const churchEvents = (await pb.collection('events').getFullList({ sort: '-date' })).slice(0, 5);

    const userIsValid = pb.authStore.isValid

    if(userIsValid){

        return goto("/dashboard", { invalidateAll: true })
    }

    if(banner){

        return { banner, events, churchEvents }
		
    } else {

        return { events, churchEvents }
    }

    
}