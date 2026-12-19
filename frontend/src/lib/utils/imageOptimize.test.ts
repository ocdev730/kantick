import { describe, expect, it } from 'vitest';
import { isImageFile, scaledDimensions, stripExtension, MAX_DIMENSION } from './imageOptimize';

function fakeFile(name: string, type: string, size = 10): File {
  const file = new File([new Uint8Array(size)], name, { type });
  return file;
}

describe('imageOptimize helpers', () => {
  it('escala imágenes grandes manteniendo proporción', () => {
    expect(scaledDimensions(3840, 2160)).toEqual({ width: MAX_DIMENSION, height: 1080 });
    expect(scaledDimensions(1000, 4000)).toEqual({ width: 480, height: MAX_DIMENSION });
  });

  it('no agranda imágenes chicas', () => {
    expect(scaledDimensions(800, 600)).toEqual({ width: 800, height: 600 });
    expect(scaledDimensions(1, 1)).toEqual({ width: 1, height: 1 });
  });

  it('reconoce imágenes por MIME o extensión', () => {
    expect(isImageFile(fakeFile('foto.png', 'image/png'))).toBe(true);
    expect(isImageFile(fakeFile('foto.webp', ''))).toBe(true);
    expect(isImageFile(fakeFile('notas.txt', 'text/plain'))).toBe(false);
  });

  it('quita la extensión del nombre', () => {
    expect(stripExtension('mi foto.final.png')).toBe('mi foto.final');
    expect(stripExtension('sin-extension')).toBe('sin-extension');
    expect(stripExtension('.png')).toBe('imagen');
  });
});
