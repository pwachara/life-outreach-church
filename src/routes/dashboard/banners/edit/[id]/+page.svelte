<script>
    import { PUBLIC_BASE_URL } from '$env/static/public'
	import { goto } from "$app/navigation"
    import { pb } from "$lib/pocketbase"

    export let data

    let { banners, bannerToEdit } = data

    const bannerImageToEditURL = `${ PUBLIC_BASE_URL }/api/files/banners/${ bannerToEdit.id }/${ bannerToEdit.image }`

    $: error = ""

    $: imageUrl = ""

    $: fileToUpload = undefined

    function uploadFile(e){

        const file = e.target.files[0]

        fileToUpload = file

        const reader = new FileReader()

        reader.onload = (e) => {

            imageUrl = e?.target?.result

        }

        // You can now use imageUrl as the src attribute for an img element

        reader.readAsDataURL(file)

        if(fileToUpload){

            return error = ""

        }
  }

    async function editBanner(){

        try {

            if(bannerToEdit.active){

                banners?.forEach(async(banner) => {

                    try {
                        await pb.collection("banners").update(banner.id, { active: false },  { $autoCancel: false })

                    } catch (err) {

                        return error = `Error - ${ err.status } - ${ err.message }`
                    }
                })

            }

            if(fileToUpload){

                await pb.collection("banners").update( bannerToEdit?.id, { name: bannerToEdit.name, image:fileToUpload, active: bannerToEdit.active })

            } else {

                await pb.collection("banners").update( bannerToEdit?.id, { name: bannerToEdit.name, active: bannerToEdit.active })

            }

            return goto("/dashboard/banners", { invalidateAll: true })
            
        } catch (err) {

            return error = `Error - ${ err.status } - ${ err.message }`
        }

    }

</script>

<section class="card max-w-lg mx-auto border-2 shadow-lg p-10">
    <header class="card-header text-center text-2xl font-bold">Edit Banner</header>
    <form class="max-w-lg mx-auto">
        <div class="p-4">
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="name" class="label place-self-center">
                    Name:
                </label>
                <input type="text" bind:value={ bannerToEdit.name } class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5" placeholder="Name of Banner" required />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-col  gap-2 mb-5">
                <label for="bannerImage" class="label min-w-fit place-self-center">
                    Banner Image:
                </label>
                {#if fileToUpload }
                    <picture class="size-36 mx-auto">
                        <img id="bannerImage" src={ imageUrl } alt="Banner" loading="lazy"/>
                    </picture>
                {:else}
                    <picture class="size-36 mx-auto">
                        <img id="bannerImage" src={ bannerImageToEditURL } alt="Banner" loading="lazy"/>
                    </picture>
                {/if}
            </fieldset>
            <fieldset class="container mx-auto flex flex-col  gap-2 mb-5">
                <label for="days" class="label min-w-fit place-self-center">
                    Banner link: <span>{ fileToUpload? fileToUpload.name : bannerToEdit.image }</span>
                </label>
                <input id="image-file" on:change={uploadFile} class="file-input file-input-bordered file-input-sm w-full max-w-xs" type="file" />
            </fieldset>
            <fieldset class="form-control w-32 mb-5">
                    <label class="label cursor-pointer">
                      <span>Active</span>
                      <input type="checkbox" class="toggle toggle-info" bind:checked={ bannerToEdit.active } />
                    </label>
            </fieldset>
        </div>
        <footer class="card-footer justify-around text-center gap-2">
        
            {#if error}
                <div class="flex justify-center items-center text-lg gap-2 py-2">
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-red-500">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z" />
                    </svg>
                    <p class="text-red-500 font-medium">{ error }</p>
                </div>
            {/if}
        
            <button class="btn variant-filled-secondary">
                <a href="/dashboard/banners">
                    Cancel
                </a>
            </button>
            <button on:click={ editBanner } type="submit" class="btn bg-blue-500 text-white hover:bg-blue-500 hover:transform hover:scale-105">Save</button>
        </footer>
    </form>
</section>
  