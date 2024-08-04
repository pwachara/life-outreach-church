<script>
    import { pb } from "$lib/pocketbase.js"
	import { goto } from '$app/navigation';
	import dayjs from 'dayjs'
    import advancedFormat from 'dayjs/plugin/advancedFormat'

    dayjs.extend(advancedFormat)

    
    export let data

    let { videos } = data

    $: error = ""

    $: deleteVideoId = ""

    $: confirmDeleteVideo = true

    function showDeleteAlert(id){

        deleteVideoId = id

        const dialog = document.getElementById("dialog")

        dialog.showModal()

    }

    function closeDialog(){
        const dialog = document.getElementById("dialog")
        dialog?.close()
    }

    async function deleteVideo(){

        try {

            await pb.collection("videos").delete(deleteVideoId)


            videos = videos?.filter(video => video.id != deleteVideoId)

            closeDialog()

            return goto("./videos", { invalidateAll: true })

        } catch (err) {

            return error = `Error - ${ err.status } - ${ err.message }`
            
        }
    }

</script>
<section class="mx-auto p-6 min-h-screen bg-gray-200">

    {#if confirmDeleteVideo}

        <dialog id="dialog" class="border-2 shadow-lg rounded-lg p-6">
            <h3 class="text-2xl tracking-wider font-semibold">Remove Video</h3>
            <hr class="my-5">
            <p class="text-2xl my-5">Are you sure you want to remove this video?</p>
            <div class="flex justify-center gap-2">
                <button on:click={ closeDialog } class="btn variant-filled-secondary">Cancel</button>
                <button on:click={ deleteVideo } class="btn bg-red-500 text-white hover:bg-red-500 hover:transform hover:scale-105">Remove</button>
            </div>
        </dialog>

    {/if}

    <h1 class="text-center text-3xl font-bold p-5">Displayed Youtube Videos</h1>
    <button class="btn bg-green-600 text-white ml-16 hover:bg-green-600 hover:transform hover:scale-105 max-w-md">
        <a href="/dashboard/videos/create">+ New Video</a>
    </button>
    <div class="grid grid-cols-1 xl:grid-cols-2 gap-4 min-w-[720px]">
        {#each videos as video(video.id)}
            <div class="rounded-lg bg-gray-100 p-10 m-10">
                <p class="text-xl font-semibold mb-5">{ video.title }</p>
                <iframe 
                    src={ video.embededLink.match(/src="([^"]*)"/)[1] } 
                    frameborder="0" title={ video.title }
                    allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen
                    >
                </iframe>
                <div class="flex justify-between items-center mt-5">
                    <p class="text-lg font-medium mt-5">{ dayjs(video.date).format("Do MMMM YYYY")}</p>
                    <button on:click={ () => showDeleteAlert(video.id) } class="btn bg-red-500 text-white hover:transform hover:scale-105 hover:bg-red-500 tooltip" data-tip="Remove Record">
                        Remove
                    </button>
                </div>
            </div>
        {/each}
    </div>
</section>

<style>
    dialog {
        animation: fade-out 0.7s ease-out;
    }

    dialog[open] {
        animation: fade-in 0.7s ease-out;
    }

    dialog[open]::backdrop {
    animation: backdrop-fade-in 0.7s ease-out forwards;
    }

@keyframes fade-in {
  0% {
    opacity: 0;
    transform: scaleY(0);
    display: none;
  }

  100% {
    opacity: 1;
    transform: scaleY(1);
    display: block;
  }
}

@keyframes fade-out {
  0% {
    opacity: 1;
    transform: scaleY(1);
    display: block;
  }

  100% {
    opacity: 0;
    transform: scaleY(0);
    display: none;
  }
}

@keyframes backdrop-fade-in {
  0% {
    background-color: rgb(0 0 0 / 0%);
  }

  100% {
    background-color: rgb(0 0 0 / 75%);
  }
}

</style>


