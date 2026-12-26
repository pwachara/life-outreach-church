import imageCompression from 'browser-image-compression';

export interface CompressionOptions {
	/** Max width in pixels (default: 1920) */
	maxWidth?: number;
	/** Max height in pixels (default: 1080) */
	maxHeight?: number;
	/** JPEG/WebP quality 0–1 (default: 0.8) */
	quality?: number;
	/** Max file size in MB (default: 2) */
	maxSizeMB?: number;
}

/**
 * Compress an image file before uploading.
 * Returns a compressed Blob (or the original file if compression fails).
 *
 * Landscape banners: 1920px wide, 0.8 quality, 2MB max
 * Portrait banners: 800px wide, 0.8 quality, 1MB max
 */
export async function compressImage(
	file: File,
	options: CompressionOptions = {}
): Promise<File | Blob> {
	const {
		maxWidth = 1920,
		maxHeight = 1080,
		quality = 0.8,
		maxSizeMB = 2
	} = options;

	try {
		const compressedBlob = await imageCompression(file, {
			maxSizeMB,
			maxWidthOrHeight: Math.max(maxWidth, maxHeight),
			useWebWorker: true,
			fileType: 'image/webp',
			initialQuality: quality
		});

		// Preserve the original file name with a .webp extension hint
		const fileName = file.name.replace(/\.[^.]+$/, '') + '.webp';
		return new File([compressedBlob], fileName, { type: 'image/webp' });
	} catch (err) {
		console.warn('Image compression failed, uploading original file:', err);
		return file;
	}
}

/**
 * Dedicated compression presets for banner images.
 */
export const bannerPresets = {
	landscape: { maxWidth: 1920, maxHeight: 1080, quality: 0.85, maxSizeMB: 2 },
	portrait: { maxWidth: 800, maxHeight: 1200, quality: 0.8, maxSizeMB: 1 }
};

/**
 * Compression preset for event images (single image for both views).
 */
export const eventPreset = { maxWidth: 1200, maxHeight: 900, quality: 0.85, maxSizeMB: 1.5 };
