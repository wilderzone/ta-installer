// Compress the PNG textures of the GUI's 3D models to WebP, in place.
//
// To add or update a model, put its uncompressed files in `public/models/<name>/`, then run
// `npm run compress-models`. The PNGs are replaced, and textures which are already WebP are ignored.

import { existsSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import sharp from 'sharp';

const models = join(dirname(fileURLToPath(import.meta.url)), '..', 'public', 'models');

/** Compress a texture, returning the size of the result. */
async function compress(input, output, isNormalMap) {
	let image = sharp(input);
	// WebP discards the color of transparent pixels. The alpha channel of a normal map is unused, but
	// can be transparent, in which case keeping it would destroy the normals.
	if (isNormalMap) image = image.removeAlpha();
	// Other textures can keep data in their alpha channel, so `exact` preserves the color beneath it.
	const { size } = await image.webp({ quality: 90, smartSubsample: true, exact: true }).toFile(output);
	return size;
}

function toWebP(uri) {
	return uri.replace(/\.png$/, '.webp');
}

async function compressModel(name) {
	const directory = join(models, name);
	const file = join(directory, 'model.gltf');
	let text = readFileSync(file, 'utf8');
	const gltf = JSON.parse(text);

	const normalMaps = new Set(
		(gltf.materials ?? [])
			.filter(material => material.normalTexture)
			.map(material => gltf.textures[material.normalTexture.index].source)
	);

	const pngs = (gltf.images ?? [])
		.map((image, index) => ({ image, index }))
		.filter(({ image }) => image.uri?.endsWith('.png'));
	if (!pngs.length) {
		console.log(`${name}: already compressed`);
		return;
	}

	// The edits below don't merge with extensions that a model already uses.
	if (gltf.extensionsUsed && !gltf.extensionsUsed.includes('EXT_texture_webp')) {
		throw new Error(`${name}: models that already use glTF extensions aren't supported`);
	}

	const originals = await Promise.all(pngs.map(async ({ image, index }) => {
		const input = join(directory, image.uri);
		const uri = toWebP(image.uri);
		const before = statSync(input).size;
		const after = await compress(input, join(directory, uri), normalMaps.has(index));
		console.log(`${name}: ${uri} ${Math.round(before / 1024)} KB -> ${Math.round(after / 1024)} KB`);
		return input;
	}));

	// Edit the text directly, since serializing the parsed glTF would reformat the whole file.
	for (const { image } of pngs) {
		text = text.replaceAll(`"${image.uri}"`, `"${toWebP(image.uri)}"`);
	}

	// glTF only allows WebP through an extension.
	const compressed = new Set(pngs.map(({ index }) => index));
	text = text.replace(/"textures"\s*:\s*\[[^\]]*\]/, textures => textures.replace(
		/"source"\s*:\s*(\d+)/g,
		(source, index) => compressed.has(Number(index))
			? `"extensions": { "EXT_texture_webp": { "source": ${index} } }`
			: source
	));
	if (!gltf.extensionsUsed) {
		text = text.replace(/^\{(\s*)/, (_, gap) => [
			'{',
			'"extensionsUsed": ["EXT_texture_webp"],',
			'"extensionsRequired": ["EXT_texture_webp"],',
			''
		].join(gap));
	}

	// Only remove the originals once the model no longer refers to them.
	writeFileSync(file, text);
	for (const original of originals) rmSync(original);
}

const names = readdirSync(models).filter(name => existsSync(join(models, name, 'model.gltf')));
await Promise.all(names.map(compressModel));
