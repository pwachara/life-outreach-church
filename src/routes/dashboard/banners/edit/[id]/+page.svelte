<script>
    export let data

    let { banner } = data

    $:error = ""

    async function editBanner(id){

        console.log("BANNER IS ", id)
    }

</script>

<section class="card w-3/4 mx-auto my-6">
    <header class="card-header text-center h4">Edit Banner</header>
    <div class="p-4">
        <form class="container mx-auto flex flex-col gap-4">
            <fieldset class="container mx-auto flex flex-row gap-2">
                <label for="name" class="label place-self-center">
                    Name:
                </label>
                <input bind:value={ banner.name } class="input" type="text" title="Banner Name" name="name" id="name" placeholder="Enter banner name" />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-row  gap-2">
                <label for="days" class="label min-w-fit place-self-center">
                    Banner Image:
                </label>
                <input bind:value={ banner.image } class="input" type="file" title="Banner Image" name="banner-image" id="banner-image" placeholder="Upload Banner Image" />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-row  gap-2">
                <label for="days" class="label min-w-fit place-self-center">
                    Active:
                </label>
                <input bind:value={ banner.active } class="input" type="checkbox" title="Banner Image" name="banner-image" id="banner-image" placeholder="Upload Banner Image" />    
            </fieldset>
    
        </form>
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
    
        <button on:click={ editBanner } type="submit" class="btn variant-filled-primary">Save</button>
        <button class="btn variant-filled-secondary">
            <a href="/dashboard/banners">
                Cancel
            </a>
        </button>
    </footer>
</section>