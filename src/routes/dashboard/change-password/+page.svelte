<script lang="ts">
	import { goto } from "$app/navigation";
    import { pb } from "#lib/pocketbase.js"

    let { data } = $props()

    let email = $derived(data.user.email)
    let oldPassword = $state("")
    let newPassword = $state("")
    let passwordConfirm = $state("")

    let error = $state("")

    async function handleChangePassword(){

        if(oldPassword === "" || newPassword === "" || passwordConfirm === ""){
            return error = "Error - Please fill all the available fields"
        }

        if(newPassword !== passwordConfirm){
            return error = "Error - New Password and Confirm New Password do not match"
        }

        try {

            await pb.collection("users").update(user.id, { password: newPassword, passwordConfirm: passwordConfirm, oldPassword: oldPassword })

            pb.authStore.clear()

            return goto("/login", { refreshAll: true})

        } catch (err) {

            return error = `Error - ${err.status} - ${ err.message }`
        }

    }
    
</script>

<section class="min-h-screen p-6 bg-gray-100 flex items-center justify-center">
    <div class="max-w-5xl  justify-center items-center">
        <div class="bg-white rounded shadow-lg p-4 md:p-8 mb-2">
          <div class="grid gap-y-2 text-sm grid-cols-1 lg:grid-cols-3 justify-center items-center">

            <div class="text-gray-600 grid justify-center items-center lg:col-span-1">
                <img src="/cross.webp" alt="the cross" class="object-cover" loading="lazy" /> 
            </div>
            
            <div class="p-4 lg:col-span-2">
                    <p class="font-medium text-2xl lg:text-4xl text-center mb-1">Change Password</p>

                    <div class="grid gap-4 text-sm grid-cols-1 md:grid-cols-5">            
                        <div class="md:col-span-5">
                            <label for="email">Email Address</label>
                            <div class="h-10 border mt-1 rounded px-4 py-2 w-full bg-gray-50">{ email }</div>
                        </div>
                        <div class="md:col-span-5">
                            <label for="oldPassword">Old Password</label>
                            <input type="password" name="oldPassword" id="oldPassword" class="h-10 border mt-1 rounded px-4 w-full bg-gray-50" bind:value={oldPassword} placeholder="**********" required />
                        </div>
                        <div class="md:col-span-5">
                            <label for="newPassword">New Password</label>
                            <input type="password" name="newPassword" id="newPassword" class="h-10 border mt-1 rounded px-4 w-full bg-gray-50" bind:value={newPassword} placeholder="**********" required />
                        </div>
                        <div class="md:col-span-5">
                            <label for="passwordConfirm">Confirm New Password</label>
                            <input type="password" name="passwordConfirm" id="passwordConfirm" class="h-10 border mt-1 rounded px-4 w-full bg-gray-50" bind:value={ passwordConfirm } placeholder="**********" required />
                        </div>
                        {#if error}
                            <p class="md:col-span-5 text-lg text-red-500 font-semibold">{ error }</p>
                        {/if}
                        <div class="w-full md:w-11">
                            <button onclick={ handleChangePassword } class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded">Submit</button>
                        </div>
                    </div>
            </div>
            
          </div>
        </div>
    </div>
</section>