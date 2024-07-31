<script>
	import { goto } from "$app/navigation";


    import { pb } from "$lib/pocketbase"

    $:email = ""

    $:password = ""

    $:error = ""

    async function handleLogin(){

        pb.collection("users").authWithPassword(email,password)
          .then(res => {

            return goto("/dashboard", { invalidateAll: true })
          })
          .catch(err => { return error = err})    

    }


</script>

<section class="min-h-screen p-6 bg-gray-100 flex items-center justify-center">
    <div class="max-w-screen-lg  justify-center items-center">
        <div class="bg-white rounded shadow-lg p-4 px-4 md:p-8 mb-6">
          <div class="grid gap-4 gap-y-2 text-sm grid-cols-1 lg:grid-cols-3 justify-center items-center">

            <div class="text-gray-600 grid justify-center items-center lg:col-span-1">
                <img src="/cross.webp" alt="the cross" class="object-cover" loading="lazy"> 
            </div>
            
            <div class="m-12 p-4 lg:col-span-2">
                    <p class="font-medium text-4xl lg:text-6xl m-4 text-center">Login</p>

                    <div class="grid gap-4 text-sm grid-cols-1 md:grid-cols-5">            
                        <div class="md:col-span-5">
                            <label for="email">Email Address</label>
                            <input type="text" name="email" id="email" class="h-10 border mt-1 rounded px-4 w-full bg-gray-50" bind:value={email} placeholder="email@domain.com" />
                        </div>
                        <div class="md:col-span-5">
                            <label for="email">Password</label>
                            <input type="password" name="password" id="password" class="h-10 border mt-1 rounded px-4 w-full bg-gray-50" bind:value={password} placeholder="**********" />
                        </div>
                        {#if error}
                            <p class="md:col-span-5 text-lg text-red-500 font-semibold">{`Error ${ error.status } - ${error.message}`}</p>
                        {/if}
                        <div class="w-full md:w-11">
                            <button on:click={ handleLogin } class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded">Submit</button>
                        </div>
                    </div>
            </div>
            
          </div>
        </div>
    </div>
</section>
