/**
 * Image optimization before storing them as attachments.
 *
 * It accepts any image the browser can decode (PNG, JPEG, WebP, AVIF, BMP,
 * SVG…), rescales it when it exceeds `MAX_DIMENSION` and re-encodes it to WebP
 * so it takes as little space as possible without noticeable quality loss.
 * GIFs are kept as they are to preserve the animation; SVGs are always
 * rasterized so no active markup is stored.
 */

/** Maximum accepted size of the original file (25 MiB). */
export const MAX_INPUT_BYTES = 25 * 1024 * 1024;
/** Maximum side (width or height) of the optimized image. */
export const MAX_DIMENSION = 1920;
/** WebP quality used when re-encoding. */
export const WEBP_QUALITY = 0.82;

export interface OptimizedImage {
  /** Final image encoded as base64 (no data: prefix). */
  base64: string;
  /** MIME type of the final image. */
  mime: string;
  /** Original name without extension (useful as alt text). */
  name: string;
  originalBytes: number;
  finalBytes: number;
}

const IMAGE_NAME = /\.(png|jpe?g|gif|webp|bmp|avif|svg)$/i;

/**
 * @param file - Chosen or pasted file.
 * @returns True when it looks like an image (by MIME type or extension).
 */
export function isImageFile(file: File): boolean {
  if (file.type.startsWith('image/')) return true;
  return IMAGE_NAME.test(file.name);
}

/**
 * Computes the output dimensions without enlarging small images.
 * @param width - Original width.
 * @param height - Original height.
 * @param max - Maximum allowed side.
 * @returns Scaled dimensions (1 px minimum).
 */
export function scaledDimensions(
  width: number,
  height: number,
  max = MAX_DIMENSION,
): { width: number; height: number } {
  const safeW = Math.max(1, Math.round(width));
  const safeH = Math.max(1, Math.round(height));
  const scale = Math.min(1, max / Math.max(safeW, safeH));
  return {
    width: Math.max(1, Math.round(safeW * scale)),
    height: Math.max(1, Math.round(safeH * scale)),
  };
}

/** @param name - File name. @returns Name without extension. */
export function stripExtension(name: string): string {
  return name.replace(/\.[^.]+$/, '') || 'imagen';
}

/** @param blob - Binary content. @returns Base64 without the data: prefix. */
export function blobToBase64(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => {
      const result = String(reader.result ?? '');
      const comma = result.indexOf(',');
      resolve(comma >= 0 ? result.slice(comma + 1) : result);
    };
    reader.onerror = () => reject(reader.error ?? new Error('No se pudo leer la imagen'));
    reader.readAsDataURL(blob);
  });
}

type DecodedImage = ImageBitmap | HTMLImageElement;

async function decodeImage(file: File): Promise<DecodedImage> {
  if (typeof createImageBitmap === 'function') {
    try {
      return await createImageBitmap(file, {
        imageOrientation: 'from-image',
      } as ImageBitmapOptions);
    } catch {
      // fall through to <img> decoding
    }
  }
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file);
    const img = new Image();
    img.onload = () => {
      URL.revokeObjectURL(url);
      resolve(img);
    };
    img.onerror = () => {
      URL.revokeObjectURL(url);
      reject(new Error('No se pudo decodificar la imagen'));
    };
    img.src = url;
  });
}

function imageSize(image: DecodedImage): { width: number; height: number } {
  if (typeof HTMLImageElement !== 'undefined' && image instanceof HTMLImageElement) {
    return {
      width: image.naturalWidth || image.width,
      height: image.naturalHeight || image.height,
    };
  }
  return { width: image.width, height: image.height };
}

function canvasToBlob(canvas: HTMLCanvasElement, type: string, quality: number): Promise<Blob> {
  return new Promise((resolve) => {
    try {
      canvas.toBlob((blob) => resolve(blob ?? new Blob([], { type })), type, quality);
    } catch {
      resolve(new Blob([], { type }));
    }
  });
}

/**
 * Optimizes an image ready to be sent to the backend.
 * @param file - Original file.
 * @returns Optimized image as base64.
 */
export async function optimizeImage(file: File): Promise<OptimizedImage> {
  if (!isImageFile(file)) throw new Error('El archivo no es una imagen');
  if (file.size > MAX_INPUT_BYTES) throw new Error('La imagen supera el máximo de 25 MB');

  const baseName = stripExtension(file.name);

  // Animated/static GIFs keep their original bytes so animation survives.
  if (file.type === 'image/gif') {
    const base64 = await blobToBase64(file);
    return {
      base64,
      mime: 'image/gif',
      name: baseName,
      originalBytes: file.size,
      finalBytes: file.size,
    };
  }

  const isSvg = file.type === 'image/svg+xml' || /\.svg$/i.test(file.name);
  const backendAcceptsOriginal = ['image/png', 'image/jpeg', 'image/webp', 'image/gif'].includes(
    file.type,
  );
  let output: Blob = file;

  try {
    const decoded = await decodeImage(file);
    const size = imageSize(decoded);
    const target = scaledDimensions(size.width, size.height);
    const canvas = document.createElement('canvas');
    canvas.width = target.width;
    canvas.height = target.height;
    const ctx = canvas.getContext('2d');
    if (!ctx) throw new Error('Canvas no disponible');
    ctx.drawImage(decoded as CanvasImageSource, 0, 0, target.width, target.height);
    if (typeof ImageBitmap !== 'undefined' && decoded instanceof ImageBitmap) decoded.close();
    const webp = await canvasToBlob(canvas, 'image/webp', WEBP_QUALITY);
    // SVG is always rasterized (never stored as active markup); formats the
    // backend does not accept (BMP/AVIF) must also become WebP. For accepted
    // raster inputs keep the original only when re-encoding made it heavier.
    if (webp.size > 0 && (isSvg || !backendAcceptsOriginal || webp.size < file.size)) {
      output = webp;
    }
  } catch (error) {
    if (isSvg) throw error;
    // Unsupported/broken decode: let the backend validate the original bytes.
    output = file;
  }

  const base64 = await blobToBase64(output);
  return {
    base64,
    mime: output.type || 'image/webp',
    name: baseName,
    originalBytes: file.size,
    finalBytes: output.size,
  };
}
