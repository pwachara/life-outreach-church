<script>
	import dayjs from 'dayjs'
    import advancedFormat from 'dayjs/plugin/advancedFormat'

    dayjs.extend(advancedFormat)

    
    export let data

    const { videos } = data

</script>
<section class="mx-auto p-6 min-h-screen bg-gray-200 max-w-md md:max-w-full">
    <h1 class="text-center text-3xl font-bold p-5 md:text-5xl">Media Center</h1>
    <p class="text-center text-xl font-medium">For all our Youtube videos click 
        <span class="text-blue-500">
            <a href="https://www.youtube.com/@lifeoutreachchurch-athiriv9851/videos" target="_blank" rel="external noopener noreferrer">here</a>
        </span>
    </p>
    <div class="flex justify-end mr-10">
			<button class="btn bg-[#91202b] text-gray-100 hover:bg-[#91202b] hover:scale-110">
				<a href="/#home">Back</a>
			</button>
		</div>

    <!-- <div class="grid grid-cols-1 xl:grid-cols-2 gap-4 min-w-[720px]"> -->

    <div class="grid grid-cols-1 xl:grid-cols-2 gap-4">
        {#each videos as video(video.id)}
            <div class="rounded-lg bg-gray-100 p-10 m-10">
                <p class="text-xl font-semibold mb-5">{ video.title }</p>
                <iframe 
                    src={ video.embededLink.match(/src="([^"]*)"/)[1] } 
                    frameborder="0" title=""
                    allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen
                    >
                    
                </iframe>
                <p class="text-lg font-medium mt-5">{ dayjs(video.date).format("Do MMMM YYYY")}</p>
            </div>
        {/each}
    </div>
</section>

<style>
    iframe {
        width: 250px;
        height: 100px;
    }
</style>
