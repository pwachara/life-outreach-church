
import imageCompression from "browser-image-compression";

export interface CompressionOptions {
    maxWidth?: number;
    maxHeight?: number;
    quality?: number;
    maxSizeMB?: number;
}

export async function compressImage(
    file: File,
    options: CompressionOptions = {}
): Promise<File> {
    const {
        maxWidth = 1920,
        maxHeight = 1080,
        quality = 0.8,
        maxSizeMB = 2
    } = options;

    if (!file.type.startsWith("image/")) {
        throw new Error("Invalid image file.");
    }

    const bitmap = await createImageBitmap(file);

    let maxWidthOrHeight: number;

    try {
        const scale = Math.min(
            maxWidth / bitmap.width,
            maxHeight / bitmap.height,
            1
        );

        maxWidthOrHeight = Math.max(
            1,
            Math.floor(
                Math.max(bitmap.width, bitmap.height) * scale
            )
        );
    } finally {
        bitmap.close();
    }

    const compressed = await imageCompression(file, {
        maxSizeMB,
        maxWidthOrHeight,
        useWebWorker: true,
        fileType: "image/webp",
        initialQuality: quality
    });

    if (!compressed.size) {
        throw new Error("Compressed image is empty.");
    }

    if (compressed.type !== "image/webp") {
        throw new Error("WebP conversion failed.");
    }

    if (compressed.size > maxSizeMB * 1024 * 1024) {
        throw new Error(
            `Image exceeds the ${maxSizeMB} MB limit.`
        );
    }

    const fileName =
        file.name.replace(/\.[^.]+$/, "") + ".webp";

    return new File([compressed], fileName, {
        type: compressed.type,
        lastModified: Date.now()
    });
}

export const bannerPresets = {
    landscape: {
        maxWidth: 1920,
        maxHeight: 800,
        quality: 0.85,
        maxSizeMB: 2
    },
    portrait: {
        maxWidth: 800,
        maxHeight: 1200,
        quality: 0.8,
        maxSizeMB: 1
    }
} satisfies Record<string, CompressionOptions>;

export const eventPreset = {
    maxWidth: 1200,
    maxHeight: 900,
    quality: 0.85,
    maxSizeMB: 1.5
} satisfies CompressionOptions;
