<script lang="ts">
    import { goto } from "$app/navigation";
    import { pb } from "#lib/pocketbase.js";
    import { compressImage, bannerPresets } from "#lib/imageCompression.ts";

    let name = $state("");
    let active = $state(false);
    let error = $state("");

    let landscapeFile = $state<File | null>(null);
    let portraitFile = $state<File | null>(null);

    let landscapeImageUrl = $state("");
    let portraitImageUrl = $state("");

    let landscapeCompressing = $state(false);
    let portraitCompressing = $state(false);
    let saving = $state(false);

    let busy = $derived(
        saving || landscapeCompressing || portraitCompressing
    );

    async function uploadLandscapeFile(e: Event): Promise<void> {
        const input = e.currentTarget as HTMLInputElement;
        const file = input.files?.[0];

        if (!file) return;

        landscapeCompressing = true;

        try {
            const compressed = await compressImage(
                file,
                bannerPresets.landscape
            );

            landscapeFile = compressed;

            const reader = new FileReader();

            reader.onload = () => {
                if (typeof reader.result === "string") {
                    landscapeImageUrl = reader.result;
                }

                landscapeCompressing = false;
            };

            reader.onerror = () => {
                error = "Failed to read landscape image.";
                landscapeCompressing = false;
            };

            reader.readAsDataURL(compressed);

            error = "";
        } catch (err: unknown) {
            console.error("Landscape image compression failed:", err);
            error = err instanceof Error
                ? err.message
                : "Failed to compress landscape image.";

            landscapeCompressing = false;
        }
    }

    async function uploadPortraitFile(e: Event): Promise<void> {
        const input = e.currentTarget as HTMLInputElement;
        const file = input.files?.[0];

        if (!file) return;

        portraitCompressing = true;

        try {
            const compressed = await compressImage(
                file,
                bannerPresets.portrait
            );

            portraitFile = compressed;

            const reader = new FileReader();

            reader.onload = () => {
                if (typeof reader.result === "string") {
                    portraitImageUrl = reader.result;
                }

                portraitCompressing = false;
            };

            reader.onerror = () => {
                error = "Failed to read portrait image.";
                portraitCompressing = false;
            };

            reader.readAsDataURL(compressed);

            error = "";
        } catch (err: unknown) {
            console.error("Portrait image compression failed:", err);
            error = err instanceof Error
                ? err.message
                : "Failed to compress portrait image.";

            portraitCompressing = false;
        }
    }

    async function addBanner(event: SubmitEvent): Promise<void> {
        event.preventDefault();

        if (busy) return;

        error = "";

        if (!name.trim()) {
            error = "Please enter a banner name.";
            return;
        }

        if (!landscapeFile) {
            error = "Please upload a landscape image.";
            return;
        }

        saving = true;

        try {
            const formData = new FormData();

            formData.append("name", name.trim());
            formData.append("active", String(active));
            formData.append("image", landscapeFile);

            if (portraitFile) {
                formData.append("imagePortrait", portraitFile);
            }

            let activeBanners: { id: string }[] = [];

            if (active) {
                activeBanners = await pb
                    .collection("banners")
                    .getFullList({
                        filter: "active = true",
                        fields: "id"
                    });
            }

            await pb.collection("banners").create(formData);

            // Deactivate the other banners after the new banner is saved.
            for (const banner of activeBanners) {
                await pb.collection("banners").update(
                    banner.id,
                    { active: false }
                );
            }

            await goto("/dashboard/banners", {
                invalidateAll: true
            });

        } catch (err: unknown) {
            console.error("Banner creation failed:", err);

            error = err instanceof Error
                ? err.message
                : "Failed to create banner.";

        } finally {
            saving = false;
        }
    }
</script>

<section class="card max-w-lg mx-auto border-2 shadow-lg p-10">
    <header class="card-header text-center text-2xl font-bold">
        Add New Banner
    </header>

    <form class="max-w-lg mx-auto" onsubmit={addBanner}>
        <div class="p-4">
            <fieldset class="container mx-auto flex flex-row gap-2 mb-5">
                <label for="name" class="label place-self-center">
                    Name:
                </label>

                <input
                    id="name"
                    type="text"
                    bind:value={name}
                    class="bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5"
                    placeholder="Name of Banner"
                    required
                />
            </fieldset>

            <!-- Landscape Image -->
            <fieldset class="container mx-auto flex flex-col gap-2 mb-5">
                <p class="label min-w-fit place-self-center font-semibold">
                    Landscape Image (Large Screens):
                </p>

                {#if landscapeCompressing}
                    <div class="flex items-center gap-2 text-sm text-blue-600 place-self-center">
                        <svg class="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                        </svg>
                        Compressing...
                    </div>
                {:else if landscapeFile}
                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">
                        <img
                            src={landscapeImageUrl}
                            alt="Landscape Banner Preview"
                            loading="lazy"
                            class="max-h-full max-w-full object-contain"
                        />
                    </div>
                {/if}

                <label for="landscape-file" class="label text-xs text-gray-500 place-self-center">
                    Recommended: 1920x800px — will be compressed to WebP ~2MB max
                </label>

                <input
                    id="landscape-file"
                    onchange={uploadLandscapeFile}
                    class="file-input file-input-bordered file-input-sm w-full max-w-xs"
                    type="file"
                    accept="image/*"
                    required
                />
            </fieldset>

            <!-- Portrait Image -->
            <fieldset class="container mx-auto flex flex-col gap-2 mb-5">
                <p class="label min-w-fit place-self-center font-semibold">
                    Portrait Image (Mobile Screens):
                </p>

                {#if portraitCompressing}
                    <div class="flex items-center gap-2 text-sm text-blue-600 place-self-center">
                        <svg class="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                        </svg>
                        Compressing...
                    </div>
                {:else if portraitFile}
                    <div class="mx-auto size-36 flex items-center justify-center overflow-hidden rounded-lg">
                        <img
                            src={portraitImageUrl}
                            alt="Portrait Banner Preview"
                            loading="lazy"
                            class="max-h-full max-w-full object-contain"
                        />
                    </div>
                {/if}

                <label for="portrait-file" class="label text-xs text-gray-500 place-self-center">
                    Recommended: 800x1200px tall — will be compressed to WebP ~1MB max (optional)
                </label>

                <input
                    id="portrait-file"
                    onchange={uploadPortraitFile}
                    class="file-input file-input-bordered file-input-sm w-full max-w-xs"
                    type="file"
                    accept="image/*"
                />
            </fieldset>

            <fieldset class="form-control w-32 mb-5">
                <label class="label cursor-pointer">
                    <span>Active</span>
                    <input
                        type="checkbox"
                        class="toggle toggle-info"
                        bind:checked={active}
                    />
                </label>
            </fieldset>
        </div>

        <footer class="card-footer justify-around text-center">
            {#if error}
                <div class="flex justify-center items-center text-lg gap-2 py-2">
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-red-500">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z" />
                    </svg>

                    <p class="text-red-500 font-medium">{error}</p>
                </div>
            {/if}

            <button
                type="submit"
                disabled={busy}
                class="btn bg-blue-500 text-white hover:bg-blue-500 hover:transform hover:scale-105"
            >
                {saving ? "Saving..." : "Save"}
            </button>

            <a href="/dashboard/banners" class="btn variant-filled-secondary">
                Cancel
            </a>
        </footer>
    </form>
</section>
