<script>
	import { goto } from "$app/navigation"
    import { pb } from "$lib/pocketbase"
    import Editor from '@tinymce/tinymce-svelte';
    import dayjs from "dayjs";

    $:dateToChange = ""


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

    export let data

    let { event } = data

    dateToChange = dayjs(event.date).format("YYYY-MM-DD")

    console.log("EVENT DATE TO BE CHANGED IS ", dateToChange)

    const eventImageURL = event.image ? `http://127.0.0.1:8090/api/files/events/${ event.id }/${ event.image }` : "/cross.jpg"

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

    async function editEvent(){

        console.log("THE CHANGED EVENT DATE IS NOW ", dateToChange)

        try {

            if(fileToUpload){

                await pb.collection("events").update( event?.id, { name: event.name, description: event.description, details: event.details, date: dateToChange, image:fileToUpload })

            } else {

                await pb.collection("events").update( event?.id, { name: event.name, description: event.description, details: event.details, date: dateToChange })

            }

            return goto("/dashboard/events", { invalidateAll: true })
            
        } catch (err) {

            return error = `Error - ${ err.status } - ${ err.message }`
        }

    }

</script>

<section class="card w-11/12 mx-auto border-2 shadow-lg p-10">
    <header class="card-header text-center text-2xl font-bold">Edit Event</header>
    <form class="w-full mx-auto">
        <div class="p-4">
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="name" class="label place-self-center">
                    Name:
                </label>
                <input type="text" bind:value={ event.name } class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5" placeholder="Name of Event" required />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="description" class="label place-self-center">
                    Description:
                </label>
                <input type="text" bind:value={ event.description } class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5" placeholder="Description of Event" required />    
            </fieldset>
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="date" class="label place-self-center">
                    Date:
                </label>
                <input type="date" bind:this={ event.date } required  />
                <input bind:value={ dateToChange } class="input" type="date" title="Leave start date" name="startDate" id="startDate" placeholder="Enter leave start date" />     
            </fieldset>
            <fieldset class="container mx-auto flex flex-col  gap-2 mb-5">
                <label for="eventImage" class="label min-w-fit place-self-center">
                    Event Image:
                </label>
                {#if fileToUpload }
                    <picture class="size-36 mx-auto">
                        <img id="eventImage" src={ imageUrl } alt="Event" loading="lazy"/>
                    </picture>
                {:else}
                    <picture class="size-36 mx-auto">
                        <img id="eventImage" src={ eventImageURL } alt="Event" loading="lazy"/>
                    </picture>
                {/if}
            </fieldset>
            <fieldset class="container mx-auto flex flex-col  gap-2 mb-5">
                <label for="days" class="label min-w-fit place-self-center">
                    Banner link: <span>{ fileToUpload? fileToUpload.name : event.image }</span>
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
                    bind:value={ event.details }
                    {conf}
                />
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
                <a href="/dashboard/events">
                    Cancel
                </a>
            </button>
            <button on:click={ editEvent } type="submit" class="btn bg-blue-500 text-white hover:bg-blue-500 hover:transform hover:scale-105">Save</button>
        </footer>
    </form>
</section>
  