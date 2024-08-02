<script>
    import { onMount } from "svelte"

    export let data

    const { user } = data

    $: verseObject = { "text": "", "reference": "", "version": "" }

    onMount(async()=> {

        const options = {method: 'GET', headers: {accept: 'application/json'}}

        fetch('https://beta.ourmanna.com/api/v1/get?format=json&order=daily', options)
                    .then(response => response.json())
                    .then(response => {

                        verseObject = {
                            text: response.verse.details.text,
                            reference: response.verse.details.reference,
                            version: response.verse.details.version
                        }})
                    .catch(err => console.error(err))


    })

</script>
<section class="flex flex-col justify-center p-4">
    <h2 class="text-2xl mb-4 text-center">Welcome { user.name}</h2>
    <div class="max-w-2xl bg-white border border-gray-200 rounded-lg shadow dark:bg-gray-800 dark:border-gray-700">

        <img class="rounded-t-lg" src="/nrsv-bible.webp" alt="Cross" loading="lazy"/>
        <div class="p-5">
            <h5 class="mb-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">Bible Verse of the Day</h5>

            <p class="mb-3 font-normal text-gray-700 dark:text-gray-400">{ verseObject.text}</p>
            <div class="flex justify-between items-center">        
                <p class="inline-flex items-center px-3 py-2 text-sm font-medium text-center text-white bg-[#740d0d] rounded-lg ">
                    { verseObject.reference }
                </p>
                <p class="text-sm font-medium text-center text-gray-600 italic">{ verseObject.version } version</p>
            </div>
        </div>
    </div>
</section>
<slot />