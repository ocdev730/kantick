import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as App from '../../../bindings/task-todo/app';
import { optimizeImage } from '../utils/imageOptimize';
import { uploadEditorImage } from './editorAttachments';

vi.mock('../../../bindings/task-todo/app', () => ({
  SaveAttachment: vi.fn(),
}));

vi.mock('../utils/imageOptimize', () => ({
  optimizeImage: vi.fn(),
}));

const saveAttachment = vi.mocked(App.SaveAttachment);
const optimize = vi.mocked(optimizeImage);

describe('uploadEditorImage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    optimize.mockResolvedValue({
      base64: 'QUJD',
      mime: 'image/webp',
      name: 'foto',
      originalBytes: 10,
      finalBytes: 3,
    });
  });

  it('optimiza la imagen y devuelve la URL guardada por Wails', async () => {
    const hash = 'a'.repeat(64);
    const url = `/attachments/${hash}.webp`;
    saveAttachment.mockResolvedValue(url);

    const result = await uploadEditorImage(new File(['x'], 'foto.png', { type: 'image/png' }));

    expect(optimize).toHaveBeenCalledTimes(1);
    expect(saveAttachment).toHaveBeenCalledWith('QUJD');
    expect(result).toEqual({ src: url, alt: 'foto' });
  });

  it('rechaza una URL de adjunto inválida devuelta por el backend', async () => {
    saveAttachment.mockResolvedValue('javascript:alert(1)');

    await expect(
      uploadEditorImage(new File(['x'], 'foto.png', { type: 'image/png' })),
    ).rejects.toThrow('El adjunto devolvió una URL inválida');
  });
});
