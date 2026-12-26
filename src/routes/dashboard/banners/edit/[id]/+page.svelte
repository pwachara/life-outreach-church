<script>
    import { PUBLIC_BASE_URL } from '$app/env/public'
	import { goto } from "$app/navigation"
    import { pb } from "#lib/pocketbase.js"
    import { compressImage, bannerPresets } from "#lib/imageCompression.ts"

    let { data } = $props()

    let { banners, bannerToEdit } = data	
    
    let bannerImageToEditURL = $derived(`${PUBLIC_BASE_URL}/api/files/banners/${bannerToEdit.id}/${bannerToEdit.image}`)
    let bannerPortraitImageToEditURL = $derived(bannerToEdit.imagePortrait ? `${PUBLIC_BASE_URL}/api/files/banners/${bannerToEdit.id}/${bannerToEdit.imagePortrait}` : "")

    let error = $state("")

    let landscapeImageUrl = $state("")
    let portraitImageUrl = $state("")

    let landscapeFileToUpload = $state(undefined)
    let portraitFileToUpload = $state(undefined)
    let landscapeCompressing = $state(false)
    let portraitCompressing = $state(false)

    /** @param {Event} e */
    async function uploadLandscapeFile(e){
        // @ts-ignore
        const file = e.target.files[0]
        if(!file) return

        landscapeCompressing = true

        // @ts-ignore
        const compressed = await compressImage(file, bannerPresets.landscape)

        landscapeFileToUpload = compressed

        const reader = new FileReader()

        reader.onload = (evt) => {
            // @ts-ignore
            landscapeImageUrl = evt?.target?.result ?? ""
            landscapeCompressing = false
        }

        reader.readAsDataURL(file)

        if(landscapeFileToUpload){
            return error = ""
        }
    }

    /** @param {Event} e */
    async function uploadPortraitFile(e){
        // @ts-ignore
        const file = e.target.files[0]
        if(!file) return

        portraitCompressing = true

        // @ts-ignore
        const compressed = await compressImage(file, bannerPresets.portrait)

        portraitFileToUpload = compressed

        const reader = new FileReader()

        reader.onload = (evt) => {
            // @ts-ignore
            portraitImageUrl = evt?.target?.result ?? ""
            portraitCompressing = false
        }

        reader.readAsDataURL(file)

        if(portraitFileToUpload){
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

            const formData = new FormData()
            formData.append("name", bannerToEdit.name)
            formData.append("active", bannerToEdit.active)

            if(landscapeFileToUpload){
                // @ts-ignore
                formData.append("image", landscapeFileToUpload)
            }

            if(portraitFileToUpload){
                // @ts-ignore
                formData.append("imagePortrait", portraitFileToUpload)
            }

            await pb.collection("banners").update(bannerToEdit?.id, formData)

            return goto("/dashboard/banners", { refreshAll: true })
            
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
            <!-- Landscape Image -->
            <fieldset class="container mx-auto flex flex-col gap-2 mb-5">
                <label class="label min-w-fit place-self-center font-semibold">
                    Landscape Image (Large Screens):
                </label>
                {#if landscapeCompressing}
                    <div class="flex items-center gap-2 text-sm text-blue-600 place-self-center">
                        <svg class="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                        </svg>
                        Compressing...
                    </div>
                {:else if landscapeFileToUpload }
                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">
                        <img src={ landscapeImageUrl } alt="Landscape Banner Preview" loading="lazy" class="max-h-full max-w-full object-contain"/>
                    </div>
                {:else if bannerImageToEditURL}
                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">
                        <img src={ bannerImageToEditURL } alt="Landscape Banner" loading="lazy" class="max-h-full max-w-full object-contain"/>
                    </div>
                {/if}
                <label class="label text-xs text-gray-500 place-self-center">
                    Current: <span>{ landscapeFileToUpload ? landscapeFileToUpload.name : bannerToEdit.image }</span>
                </label>
                <input on:change={uploadLandscapeFile} class="file-input file-input-bordered file-input-sm w-full max-w-xs" type="file" />
            </fieldset>

            <!-- Portrait Image -->
            <fieldset class="container mx-auto flex flex-col gap-2 mb-5">
                <label class="label min-w-fit place-self-center font-semibold">
                    Portrait Image (Mobile Screens):
                </label>
                {#if portraitCompressing}
                    <div class="flex items-center gap-2 text-sm text-blue-600 place-self-center">
                        <svg class="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                        </svg>
                        Compressing...
                    </div>
                {:else if portraitFileToUpload }
                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">
                        <img src={ portraitImageUrl } alt="Portrait Banner Preview" loading="lazy" class="max-h-full max-w-full object-contain"/>
                    </div>
                {:else if bannerPortraitImageToEditURL}
                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">
                        <img src={ bannerPortraitImageToEditURL } alt="Portrait Banner" loading="lazy" class="max-h-full max-w-full object-contain"/>
                    </div>
                {:else}
                    <p class="text-sm text-gray-400 italic text-center">No portrait image uploaded</p>
                {/if}
                <label class="label text-xs text-gray-500 place-self-center">
                    Recommended: 800x1200px tall — will be compressed to WebP ~1MB max (optional)
                </label>
                <input on:change={uploadPortraitFile} class="file-input file-input-bordered file-input-sm w-full max-w-xs" type="file" />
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
  