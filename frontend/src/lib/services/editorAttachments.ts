/**
 * Attachment adapter for the editor: optimizes an image and stores it through
 * the Wails backend. The editor library stays unaware of upload/storage details.
 */
import * as App from '../../../bindings/task-todo/app';
import { sanitizeImageSrc } from '../utils/richText';
import { optimizeImage } from '../utils/imageOptimize';

export interface UploadedEditorImage {
  src: string;
  alt: string;
}

/**
 * Optimize and store an image attachment.
 * @param file - Chosen, pasted or dropped image file.
 * @returns Public attachment URL and a default alt text.
 */
export async function uploadEditorImage(file: File): Promise<UploadedEditorImage> {
  const optimized = await optimizeImage(file);
  const url = await App.SaveAttachment(optimized.base64);
  if (sanitizeImageSrc(url) === null) throw new Error('El adjunto devolvió una URL inválida');
  return { src: url, alt: optimized.name };
}
