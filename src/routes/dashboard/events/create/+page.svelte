<script>
    import { onMount } from "svelte"
    import { pb } from "#lib/pocketbase.js"
    import { goto } from "$app/navigation"
    import { compressImage, eventPreset } from "#lib/imageCompression.ts"

    $: name = ""
    $: description = ""
    $: date = ""
    $: editor = ""
    $: imageUrl = ""
    $: fileToUpload = null
    $: compressing = false

    $: error = ""
      
      export let toolbarOptions = [
          [{ header: [1, 2, 3, false] }, "bold", "italic"],
          [{ 'color': [] }, { 'background': [] }],
          [ "underline", "blockquote", "link", "strike"],
          [{ list: "ordered" }, { list: "bullet" }, { list: 'check' }],
          [{ 'script': 'sub'}, { 'script': 'super' }],      // superscript/subscript
          [{ 'indent': '-1'}, { 'indent': '+1' }],   
          [{ align: [] }],
          ["clean"]
      ];

      let quill = null
      
    onMount(async () => {
          const { default: Quill } = await import("quill");
      
      quill = new Quill(editor, {
        modules: {
          toolbar: toolbarOptions
        },
        theme: "snow",
        placeholder: "Write the event details here..."
      });
    });

    /** @param {Event} e */
    async function uploadFile(e){
        // @ts-ignore
        const file = e.target.files[0]
        if(!file) return

        compressing = true

        // @ts-ignore
        const compressed = await compressImage(file, eventPreset)

        // @ts-ignore - compressed File/Blob assigned to null-typed state
        fileToUpload = compressed

        const reader = new FileReader()

        reader.onload = (evt) => {
            // @ts-ignore
            imageUrl = evt?.target?.result ?? ""
            compressing = false
        }

        reader.readAsDataURL(file)

        if(fileToUpload){
            return error = ""
        }
    }

    async function addEvent(){

        const formData = new FormData()
        formData.append("name", name)
        formData.append("description", description)
        formData.append("date", date)
        formData.append("details", quill.getSemanticHTML())
        // @ts-ignore
        formData.append("image", fileToUpload)

        try {  
                await pb.collection("events").create(formData)

                return goto("/dashboard/events", { refreshAll: true })

        } catch (err) {
            
            error = "Error - " + err.status + " - " + err.message

            return error

        }
    }

</script>

<section class="card max-w-full mx-auto border-2 shadow-lg p-10">
    <header class="card-header text-center text-2xl font-bold">Add New Event</header>
    <form class="max-w-full mx-auto" action="" >
        <div class="p-4">
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="name" class="label place-self-center">
                    Name:
                </label>
                <input type="text" bind:value={ name } class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5" placeholder="Name of Event" required />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="description" class="label place-self-center">
                    Description:
                </label>
                <input type="text" bind:value={ description } class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5" placeholder="Event Description" required />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="date" class="label place-self-center">
                    Date:
                </label>
                <input bind:value={ date } 
                        class="input" type="date" title="Event date" 
                        name="date" id="date" 
                        placeholder="Enter Event date" />     
            </fieldset>
            <fieldset class="container mx-auto flex flex-col  gap-2 mb-5">
                <label for="eventImage" class="label min-w-fit place-self-center">
                    Event Image:
                </label>
                {#if compressing}
                    <div class="flex items-center gap-2 text-sm text-blue-600 place-self-center">
                        <svg class="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                        </svg>
                        Compressing...
                    </div>
                {:else if fileToUpload }
                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">
                        <img id="eventImage" src={ imageUrl } alt="Event" loading="lazy" class="max-h-full max-w-full object-contain"/>
                    </div>
                {/if}
            </fieldset>
            <fieldset class="container mx-auto flex flex-row  gap-2 mb-5">
                <label for="days" class="label min-w-fit place-self-center">
                    Event link: <span class="text-xs text-gray-500">Will be compressed to WebP ~1.5MB max</span>
                </label>
                 
                <input id="image-file" on:change={uploadFile} class="file-input file-input-bordered file-input-sm w-full max-w-xs" type="file" required />
            </fieldset>
            <fieldset class="container mx-auto flex flex-col gap-2 mb-5">
                <label for="name" class="label place-self-center">
                    Details:
                </label>
                <div class="editor-wrapper">
                    <div bind:this={editor} />
                </div>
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
                <a href="/dashboard/events">
                    Cancel
                </a>
            </button>
            <button on:click={ addEvent } type="submit" class="btn bg-blue-500 text-white hover:bg-blue-500 hover:transform hover:scale-105">Save</button>
        </footer>
    </form>
</section>

<style>
    @import 'https://cdn.jsdelivr.net/npm/quill@2/dist/quill.snow.css';
</style>