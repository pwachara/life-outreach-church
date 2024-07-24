<script>
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase.js';
	import { redirect } from '@sveltejs/kit';


    export let data

    let { banners } = data

    $: error = ""

    $: deleteBannerId = ""

    $: confirmDeleteBanner = true

    function showDeleteAlert(id){

        console.log("THIS IS THE RECORD ID TO BE DELETED ", id)

        deleteBannerId = id

        const dialog = document.getElementById("dialog")

        dialog.showModal()

    }

    function closeDialog(){
        const dialog = document.getElementById("dialog")
        dialog?.close()
    }

    async function deleteBanner(){

        try {

            await pb.collection("banners").delete(deleteBannerId)


            banners = banners?.filter(banner => banner.id != deleteBannerId)

            closeDialog()

            return goto("./banners", { invalidateAll: true })

        } catch (err) {

            return error = `Error - ${ err.status } - ${ err.message }`
            
        }
    }


</script>

<section class="container mx-auto bg-gray-100">

    {#if confirmDeleteBanner}

        <dialog id="dialog" class="border-2 shadow-lg rounded-lg p-6">
            <h3 class="text-2xl tracking-wider font-semibold">Delete Banner</h3>
            <hr class="my-5">
            <p class="text-2xl my-5">Are you sure you want to delete this item?</p>
            <div class="flex justify-center gap-2">
                <button on:click={ closeDialog } class="btn variant-filled-secondary">Cancel</button>
                <button on:click={ deleteBanner } class="btn bg-red-500 text-white hover:bg-red-500 hover:transform hover:scale-105">Delete</button>
            </div>
        </dialog>

    {/if}

    <h1 class="text-3xl font-bold p-6">Banners Listing</h1>
    <button class="btn bg-green-600 text-white ml-6 hover:bg-green-600 hover:transform hover:scale-105">
        <a href="/dashboard/banners/create">+ New Banner</a>
    </button>
    <div class="grid xl:grid-cols-3 gap-8 p-6">
        {#each banners as banner(banner.id) }
            <div class="card card-compact bg-base-100 w-96 shadow-xl">
                <figure>
                    <img
                    src={ `http://127.0.0.1:8090/api/files/banners/${ banner.id }/${ banner.image }` }
                    alt="Banner" loading="lazy"/>
                </figure>
                <div class="card-body">
                    <h2 class="card-title capitalize">{ banner.name }</h2>
                    <p class="font-medium tracking-widest pt-4"><span class={banner.active? "bg-green-200 rounded-xl p-2" :"bg-red-200 rounded-xl p-2"}>{ banner.active? "" : "NOT " }ACTIVE</span></p>
                    <div class="card-actions justify-end">
                        <a href={`./banners/edit/${banner.id}`} class="btn bg-blue-500 text-white hover:transform hover:scale-105 hover:bg-blue-500 pt-3 tooltip" data-tip="Edit Record">
                            <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="size-6">
                                <path stroke-linecap="round" stroke-linejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0 1 15.75 21H5.25A2.25 2.25 0 0 1 3 18.75V8.25A2.25 2.25 0 0 1 5.25 6H10" />
                            </svg>
                        </a>
                        <button on:click={ () => showDeleteAlert(banner.id) } class="btn bg-red-500 text-white hover:transform hover:scale-105 hover:bg-red-500 tooltip" data-tip="Delete Record">
                            <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="size-6">
                                <path stroke-linecap="round" stroke-linejoin="round" d="m14.74 9-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 0 1-2.244 2.077H8.084a2.25 2.25 0 0 1-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 0 0-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 0 1 3.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 0 0-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 0 0-7.5 0" />
                            </svg>
                        </button>
    
                    </div>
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
