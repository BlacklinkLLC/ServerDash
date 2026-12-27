// The middle square of a picture, made small enough for a profile. Photos
// also lose their location and other hidden details this way.
export async function squarePicture(file, size = 256) {
	const image = new Image();
	image.src = URL.createObjectURL(file);
	try {
		await image.decode();
	} catch {
		throw new Error("That file isn't a picture this browser can open.");
	} finally {
		URL.revokeObjectURL(image.src);
	}
	const { x, y, side } = middleSquare(image.naturalWidth || size, image.naturalHeight || size);
	const canvas = document.createElement('canvas');
	canvas.width = canvas.height = size;
	canvas.getContext('2d').drawImage(image, x, y, side, side, 0, 0, size, size);
	// Browsers that can't write WebP make a PNG instead.
	return new Promise((resolve, reject) => canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("Couldn't read that picture."))), 'image/webp', 0.9));
}

export function middleSquare(width, height) {
	const side = Math.min(width, height);
	return { x: (width - side) / 2, y: (height - side) / 2, side };
}
