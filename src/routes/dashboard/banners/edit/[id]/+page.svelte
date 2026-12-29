
<script>
    import { PUBLIC_BASE_URL } from "$env/static/public"
    import { goto } from "$app/navigation"
    import { pb } from "#lib/pocketbase.js"
    import { compressImage, bannerPresets } from "#lib/imageCompression.ts"
    import { untrack } from "svelte"

    let { data } = $props()

    let banners = $derived(data.banners)

    // Create a reactive, editable copy of the banner.
    let bannerToEdit = $state(
        untrack(() => ({ ...data.bannerToEdit }))
    )

    let bannerImageToEditURL = $derived(
        bannerToEdit.image
            ? `${PUBLIC_BASE_URL}/api/files/banners/${bannerToEdit.id}/${bannerToEdit.image}`
            : ""
    )

    let bannerPortraitImageToEditURL = $derived(
        bannerToEdit.imagePortrait
            ? `${PUBLIC_BASE_URL}/api/files/banners/${bannerToEdit.id}/${bannerToEdit.imagePortrait}`
            : ""
    )

    let error = $state("")
    let saving = $state(false)

    let landscapeImageUrl = $state("")
    let portraitImageUrl = $state("")

    /** @type {File | undefined} */
    let landscapeFileToUpload = $state(undefined)

    /** @type {File | undefined} */
    let portraitFileToUpload = $state(undefined)

    let landscapeCompressing = $state(false)
    let portraitCompressing = $state(false)

    let busy = $derived(
        saving || landscapeCompressing || portraitCompressing
    )

    // Reset the form if SvelteKit reuses this component
    // with new page data.
    $effect(() => {
        bannerToEdit = { ...data.bannerToEdit }

        landscapeFileToUpload = undefined
        portraitFileToUpload = undefined

        landscapeImageUrl = ""
        portraitImageUrl = ""

        error = ""
    })

    /**
     * Format errors from PocketBase or image compression.
     * @param {any} err
     */
    function formatError(err) {
        const status = err?.status ? ` - ${err.status}` : ""
        const message = err?.message || "Something went wrong"

        return `Error${status} - ${message}`
    }

    /**
     * Convert an image into a preview URL.
     * @param {Blob} file
     * @returns {Promise<string>}
     */
    function readImage(file) {
        return new Promise((resolve, reject) => {
            const reader = new FileReader()

            reader.onload = () => {
                resolve(String(reader.result ?? ""))
            }

            reader.onerror = () => {
                reject(new Error("Unable to read image"))
            }

            reader.readAsDataURL(file)
        })
    }

    /**
     * Compress and preview the landscape image.
     * @param {Event} e
     */
    async function uploadLandscapeFile(e) {
        const input = /** @type {HTMLInputElement} */ (e.currentTarget)
        const file = input.files?.[0]

        if (!file || busy) return

        error = ""
        landscapeCompressing = true

        try {
            const compressed = await compressImage(
                file,
                bannerPresets.landscape
            )

            const preview = await readImage(compressed)

            landscapeFileToUpload = compressed
            landscapeImageUrl = preview

        } catch (err) {
            error = formatError(err)
            input.value = ""

        } finally {
            landscapeCompressing = false
        }
    }

    /**
     * Compress and preview the portrait image.
     * @param {Event} e
     */
    async function uploadPortraitFile(e) {
        const input = /** @type {HTMLInputElement} */ (e.currentTarget)
        const file = input.files?.[0]

        if (!file || busy) return

        error = ""
        portraitCompressing = true

        try {
            const compressed = await compressImage(
                file,
                bannerPresets.portrait
            )

            const preview = await readImage(compressed)

            portraitFileToUpload = compressed
            portraitImageUrl = preview

        } catch (err) {
            error = formatError(err)
            input.value = ""

        } finally {
            portraitCompressing = false
        }
    }

    /**
     * Save the edited banner.
     * @param {SubmitEvent} e
    */

    async function editBanner(e) {
        e.preventDefault()

        if (busy) return

        error = ""

        const name = bannerToEdit.name.trim()

        if (!name) {
            error = "Please enter a banner name"
            return
        }

        saving = true

        try {

            // Prepare form data
            const formData = new FormData()

            formData.append("name", name)
            formData.append("active", String(bannerToEdit.active))

            if (landscapeFileToUpload) {
                formData.append("image", landscapeFileToUpload)
            }

            if (portraitFileToUpload) {
                formData.append("imagePortrait", portraitFileToUpload)
            }

            // STEP 1: Deactivate other banners first
            if (bannerToEdit.active) {

                console.log("Fetching other active banners...")

                const activeBanners = await pb
                    .collection("banners")
                    .getFullList({
                        filter: `active = true && id != "${bannerToEdit.id}"`
                    })

                console.log("Other active banners:", activeBanners)

                for (const banner of activeBanners) {

                    console.log("Deactivating:", banner.id)

                    await pb.collection("banners").update(
                        banner.id,
                        { active: false },
                        { requestKey: null }
                    )

                    console.log("Successfully deactivated:", banner.id)
                }
            }

            // STEP 2: Update selected banner
            console.log("Updating selected banner:", bannerToEdit.id)

            const updatedBanner = await pb.collection("banners").update(
                bannerToEdit.id,
                formData,
                { requestKey: null }
            )

            console.log("Banner successfully updated:", updatedBanner)

            // STEP 3: Navigate
            await goto("/dashboard/banners", {
                invalidateAll: true
            })

        // } catch (err) {

        //     console.error("BANNER UPDATE ERROR:", err)
        //     console.error("HTTP STATUS:", err.status)
        //     console.error("POCKETBASE RESPONSE:", err.response)

        //     error = `${err.message} ${
        //         JSON.stringify(err.response?.data ?? {})
        //     }`

        // } finally {
        //     saving = false
        // }

        } catch (err) {

            console.error("FULL ERROR:", err)

            console.log(
                "POCKETBASE ERROR DETAILS:",
                JSON.stringify(err.response, null, 2)
            )

            console.log(
                "ERROR DATA:",
                JSON.stringify(err.response?.data, null, 2)
            )

            error = formatError(err)

        } finally {
            saving = false
        }
    }
</script>

<section class="card max-w-lg mx-auto border-2 shadow-lg p-10">

    <header class="card-header text-center text-2xl font-bold">
        Edit Banner
    </header>

    <form class="max-w-lg mx-auto" onsubmit={editBanner}>

        <div class="p-4">

            <!-- Banner Name -->
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">

                <label for="name" class="label place-self-center">
                    Name:
                </label>

                <input
                    id="name"
                    name="name"
                    type="text"
                    bind:value={bannerToEdit.name}
                    class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5"
                    placeholder="Name of Banner"
                    disabled={saving}
                    required
                />

            </fieldset>

            <!-- Landscape Image -->
            <fieldset class="container mx-auto flex flex-col gap-2 mb-5">

                <label
                    for="landscape-image"
                    class="label min-w-fit place-self-center font-semibold"
                >
                    Landscape Image (Large Screens):
                </label>

                {#if landscapeCompressing}

                    <div class="flex items-center gap-2 text-sm text-blue-600 place-self-center">

                        <svg
                            class="animate-spin h-5 w-5"
                            xmlns="http://www.w3.org/2000/svg"
                            fill="none"
                            viewBox="0 0 24 24"
                        >
                            <circle
                                class="opacity-25"
                                cx="12"
                                cy="12"
                                r="10"
                                stroke="currentColor"
                                stroke-width="4"
                            ></circle>

                            <path
                                class="opacity-75"
                                fill="currentColor"
                                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
                            ></path>
                        </svg>

                        Compressing...

                    </div>

                {:else if landscapeImageUrl || bannerImageToEditURL}

                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">

                        <img
                            src={landscapeImageUrl || bannerImageToEditURL}
                            alt="Landscape Banner Preview"
                            loading="lazy"
                            class="max-h-full max-w-full object-contain"
                        />

                    </div>

                {:else}

                    <p class="text-sm text-gray-400 italic text-center">
                        No landscape image uploaded
                    </p>

                {/if}

                <p class="text-xs text-gray-500 place-self-center">
                    Current:
                    <span>
                        {landscapeFileToUpload?.name || bannerToEdit.image || "None"}
                    </span>
                </p>

                <input
                    id="landscape-image"
                    type="file"
                    accept="image/*"
                    onchange={uploadLandscapeFile}
                    disabled={busy}
                    class="file-input file-input-bordered file-input-sm w-full max-w-xs"
                />

            </fieldset>

            <!-- Portrait Image -->
            <fieldset class="container mx-auto flex flex-col gap-2 mb-5">

                <label
                    for="portrait-image"
                    class="label min-w-fit place-self-center font-semibold"
                >
                    Portrait Image (Mobile Screens):
                </label>

                {#if portraitCompressing}

                    <div class="flex items-center gap-2 text-sm text-blue-600 place-self-center">

                        <svg
                            class="animate-spin h-5 w-5"
                            xmlns="http://www.w3.org/2000/svg"
                            fill="none"
                            viewBox="0 0 24 24"
                        >
                            <circle
                                class="opacity-25"
                                cx="12"
                                cy="12"
                                r="10"
                                stroke="currentColor"
                                stroke-width="4"
                            ></circle>

                            <path
                                class="opacity-75"
                                fill="currentColor"
                                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
                            ></path>
                        </svg>

                        Compressing...

                    </div>

                {:else if portraitImageUrl || bannerPortraitImageToEditURL}

                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">

                        <img
                            src={portraitImageUrl || bannerPortraitImageToEditURL}
                            alt="Portrait Banner Preview"
                            loading="lazy"
                            class="max-h-full max-w-full object-contain"
                        />

                    </div>

                {:else}

                    <p class="text-sm text-gray-400 italic text-center">
                        No portrait image uploaded
                    </p>

                {/if}

                <p class="text-xs text-gray-500 place-self-center">
                    Current:
                    <span>
                        {portraitFileToUpload?.name || bannerToEdit.imagePortrait || "None"}
                    </span>
                </p>

                <p class="text-xs text-gray-500 place-self-center">
                    Recommended: 800x1200px tall — will be compressed
                    to WebP ~1MB max (optional)
                </p>

                <input
                    id="portrait-image"
                    type="file"
                    accept="image/*"
                    onchange={uploadPortraitFile}
                    disabled={busy}
                    class="file-input file-input-bordered file-input-sm w-full max-w-xs"
                />

            </fieldset>

            <!-- Active Status -->
            <fieldset class="form-control w-32 mb-5">

                <label class="label cursor-pointer">

                    <span>Active</span>

                    <input
                        type="checkbox"
                        class="toggle toggle-info"
                        bind:checked={bannerToEdit.active}
                        disabled={saving}
                    />

                </label>

            </fieldset>

        </div>

        <footer class="card-footer justify-around text-center gap-2">

            {#if error}

                <div
                    role="alert"
                    class="flex justify-center items-center text-lg gap-2 py-2"
                >

                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke-width="1.5"
                        stroke="currentColor"
                        class="w-6 h-6 text-red-500"
                    >
                        <path
                            stroke-linecap="round"
                            stroke-linejoin="round"
                            d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z"
                        />
                    </svg>

                    <p class="text-red-500 font-medium">
                        {error}
                    </p>

                </div>

            {/if}

            <a
                href="/dashboard/banners"
                class="btn variant-filled-secondary"
            >
                Cancel
            </a>

            <button
                type="submit"
                disabled={busy}
                class="btn bg-blue-500 text-white hover:bg-blue-500 hover:transform hover:scale-105 disabled:opacity-50 disabled:cursor-not-allowed"
            >
                {#if saving}
                    Saving...
                {:else if landscapeCompressing || portraitCompressing}
                    Compressing...
                {:else}
                    Save
                {/if}
            </button>

        </footer>

    </form>

</section>
