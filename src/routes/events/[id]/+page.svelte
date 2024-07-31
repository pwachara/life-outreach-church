<script>
	import { PUBLIC_BASE_URL } from '$env/static/public'
	import dayjs from 'dayjs'
	import advancedFormat from 'dayjs/plugin/advancedFormat'
	import { page } from "$app/stores"
	import { pb } from '$lib/pocketbase.js';

	dayjs.extend(advancedFormat)

	export let data

	const { event, error } = data

	let eventImageURL =	PUBLIC_BASE_URL + '/api/files/' + event.collectionId + '/' + event.id + '/' + event?.image

</script>

<div class="container mx-auto px-4 py-10">
	{#if error }
		<p class="font-semibold text-red-500 text-lg">Sorry, there was an error loading the page.</p>
	{/if}
	<article class="bg-gray-100 p-6 rounded-lg shadow-md">
		<h2 class="text-3xl font-bold mb-4">{event.name}</h2>
		<p class="text-gray-600 mb-4">
			<span class="font-semibold">{dayjs(event.date).format('Do MMMM YYYY')}</span>
		</p>
		<div class="grid grid-cols-1 lg:grid-cols-4">
			<div>
				{#if event.image}
					<img src={eventImageURL} alt="Event" class="w-full rounded mb-6 span" loading="lazy" />
				{:else}
					<img src="/cross.webp" alt="Event" class="w-full rounded mb-6 span" loading="lazy"/>
				{/if}
				<p class="italic">{event.description}</p>
			</div>
			<div class="prose prose-lg max-w-none col-span-3 py-4 lg:py-0 lg:px-24">
				{@html event.details}
			</div>
		</div>
		<div class="flex justify-end">
			<button class="btn bg-[#91202b] text-gray-100 hover:bg-[#91202b] hover:scale-110">
				<a href="/#events">Back</a>
			</button>
		</div>
	</article>
</div>
