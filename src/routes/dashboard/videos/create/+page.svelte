<script>
    import { pb } from "#lib/pocketbase.js"
    import { goto } from "$app/navigation"

    $: title = ""
    $: embededLink = ""
    $: date = ""
    $: error = ""

    async function addVideo(){

        const newVideo = {
            "title": title,
            "embededLink": embededLink,
            "date": date
        }

        try {  
                await pb.collection("videos").create(newVideo)

                return goto("/dashboard/videos", { refreshAll: true })

        } catch (err) {
            
            error = "Error - " + err.status + " - " + err.message

            return error

        }
    }

</script>

<section class="card max-w-5xl mx-auto border-2 shadow-lg p-10">
    <header class="card-header text-center text-2xl font-bold">Add New Video</header>
    <form class="w-full mx-auto">
        <div class="w-full p-4">
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="title" class="label place-self-center">
                    Title:
                </label>
                <input type="text" name="title" bind:value={ title } class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5" placeholder="Title of Video" required />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="link" class="label place-self-center">
                    Embeded Link:
                </label>
                <input type="text" name="link" bind:value={ embededLink } class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5" placeholder="Embeded Link" required />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="date" class="label place-self-center">
                    Video Date:
                </label>
                <input type="date" name="date" bind:value={ date } class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5" placeholder="Date" required />    
            </fieldset>

        </div>
        <footer class="card-footer justify-around text-center">
        
            {#if error}
                <div class="flex justify-center items-center text-lg gap-2 py-2">
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-red-500">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z" />
                    </svg>
                    <p class="text-red-500 font-medium">{ error }</p>
                </div>
            {/if}
        
            <button class="btn variant-filled-secondary">
                <a href="/dashboard/videos">
                    Cancel
                </a>
            </button>
            <button on:click={ addVideo } type="submit" class="btn bg-blue-500 text-white hover:bg-blue-500 hover:transform hover:scale-105">Save</button>
        </footer>
    </form>
</section>