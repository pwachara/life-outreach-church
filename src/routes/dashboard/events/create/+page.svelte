<script>
    import { pb } from "$lib/pocketbase"
    import { goto } from "$app/navigation"
    import Editor from '@tinymce/tinymce-svelte';
    import dayjs from "dayjs";

    $: name = ""
    $: description = ""
    $: date = ""
    $: details = ""
    $: imageUrl = ""
    $: fileToUpload = null

    $: error = ""

    let conf = {
        height: 500,
        menubar: true,
        plugins: [
            'advlist', 'autolink', 'lists', 'link', 'image', 'charmap',
            'anchor', 'searchreplace', 'visualblocks', 'code', 'fullscreen',
            'insertdatetime', 'media', 'table', 'preview', 'help', 'wordcount'
        ],
        toolbar: 'undo redo | blocks | ' +
            'bold italic forecolor | alignleft aligncenter ' +
            'alignright alignjustify | bullist numlist outdent indent | ' +
            'removeformat | help',
    }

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

    async function addEvent(){

        const newEvent = {
            "name": name,
            "description": description,
            "date": date,
            "details": details,
            "image": fileToUpload,
        }

        try {  
                await pb.collection("events").create(newEvent)

                return goto("/dashboard/events", { invalidateAll: true })

        } catch (err) {
            
            error = "Error - " + err.status + " - " + err.message

            return error

        }
    }

</script>

<section class="card max-w-lg mx-auto border-2 shadow-lg p-10">
    <header class="card-header text-center text-2xl font-bold">Add New Event</header>
    <form class="max-w-lg mx-auto" action="" >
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
                {#if fileToUpload }
                    <picture class="size-36 mx-auto">
                        <img id="eventImage" src={ imageUrl } alt="Event" loading="lazy"/>
                    </picture>
                {/if}
            </fieldset>
            <fieldset class="container mx-auto flex flex-row  gap-2 mb-5">
                <label for="days" class="label min-w-fit place-self-center">
                    Event link:
                </label>
                 
                <input id="image-file" on:change={uploadFile} class="file-input file-input-bordered file-input-sm w-full max-w-xs" type="file" required />
            </fieldset>
            <fieldset class="container mx-auto flex flex-col gap-2 mb-5">
                <label for="name" class="label place-self-center">
                    Details:
                </label>
            
                <Editor
                    licenseKey='gpl'
                    scriptSrc='/src/lib/tinymce/tinymce.min.js'
                    bind:value={ details }
                    {conf}
                />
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
        
            <button on:click={ addEvent } type="submit" class="btn bg-blue-500 text-white hover:bg-blue-500 hover:transform hover:scale-105">Save</button>
            <button class="btn variant-filled-secondary">
                <a href="/dashboard/events">
                    Cancel
                </a>
            </button>
        </footer>
    </form>
</section>