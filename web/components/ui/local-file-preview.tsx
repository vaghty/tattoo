"use client";
import { useEffect, useState } from 'react';

export const MEDIA_FILE_LIMIT = 5 * 1024 * 1024;
type ImageMime = 'image/jpeg' | 'image/png';
type ImageInfo = { mime: ImageMime; width: number; height: number };
export type LocalPreview =
  | { state: 'loading' }
  | { state: 'invalid'; message: string }
  | { state: 'ready'; source: string; width: number; height: number };

export function selectedMediaKind(file: File, allowVideo: boolean): 'image' | 'video' | null {
  const mime = file.type.toLowerCase(), unlabelled = !mime || mime === 'application/octet-stream';
  if (mime === 'image/jpeg' || mime === 'image/png' || (unlabelled && /\.(jpe?g|png)$/i.test(file.name))) return 'image';
  if (allowVideo && (mime === 'video/mp4' || (unlabelled && /\.mp4$/i.test(file.name)))) return 'video';
  return null;
}

// Mirror the server's pixel budget so a tiny compressed file cannot request a
// huge browser decode. This is only a preview check; upload validation stays
// authoritative. Never admit an SVG or trust a file-name/MIME declaration.
export function previewImageInfo(bytes: Uint8Array): ImageInfo | null {
  const u16 = (i: number) => bytes[i] * 256 + bytes[i + 1];
  const u32 = (i: number) => u16(i) * 65536 + u16(i + 2);
  const bounded = (mime: ImageMime, width: number, height: number): ImageInfo | null =>
    width >= 1 && height >= 1 && width <= 4096 && height <= 4096 && width * height <= 16000000
      ? { mime, width, height } : null;
  if (bytes.length >= 24 && [137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82].every((n, i) => bytes[i] === n)) {
    return bounded('image/png', u32(16), u32(20));
  }
  if (bytes[0] !== 255 || bytes[1] !== 216) return null;
  for (let i = 2; i + 4 < bytes.length;) {
    if (bytes[i++] !== 255) return null;
    while (bytes[i] === 255) i++;
    const marker = bytes[i++];
    if (marker === 0xda || marker === 0xd9) return null;
    const length = u16(i);
    if (!Number.isFinite(length) || length < 2 || i + length > bytes.length) return null;
    if (marker === 0xc0 || marker === 0xc1 || marker === 0xc2) {
      return length >= 8 ? bounded('image/jpeg', u16(i + 5), u16(i + 3)) : null;
    }
    i += length;
  }
  return null;
}

const loading: LocalPreview = { state: 'loading' };
const invalid: LocalPreview = { state: 'invalid', message: 'عکس قابل پیش‌نمایش نیست. یک JPEG یا PNG سالم با ابعاد حداکثر ۴۰۹۶ پیکسل انتخاب کن.' };

export function useLocalFilePreview(file: File | null): LocalPreview | null {
  const [preview, setPreview] = useState<{ file: File; value: LocalPreview } | null>(null);
  useEffect(() => {
    setPreview(null);
    if (!file) return;
    if (file.size < 1 || file.size > MEDIA_FILE_LIMIT || selectedMediaKind(file, false) !== 'image') {
      setPreview({ file, value: invalid });
      return;
    }
    const reader = new FileReader();
    let active = true;
    let decoding: HTMLImageElement | null = null;
    const update = (value: LocalPreview) => { if (active) setPreview({ file, value }); };
    const releaseImage = () => {
      if (!decoding) return;
      decoding.removeAttribute('src');
      decoding = null;
    };
    async function decode(source: string) {
      // A valid header is not a valid image. Do not unlock Save until the
      // browser has decoded this exact, dimension-bounded selection.
      const image = new Image();
      decoding = image;
      try {
        image.src = source;
        await image.decode();
        const width = image.naturalWidth, height = image.naturalHeight;
        if (!width || !height || width > 4096 || height > 4096 || width * height > 16000000) {
          update(invalid);
          return;
        }
        update({ state: 'ready', source, width, height });
      } catch {
        update(invalid);
      } finally {
        if (decoding === image) releaseImage();
      }
    }
    reader.onerror = () => update(invalid);
    reader.onload = () => {
      if (!active || !(reader.result instanceof ArrayBuffer)) return;
      const info = previewImageInfo(new Uint8Array(reader.result));
      if (!info) { update(invalid); return; }
      // A typed data URL works under the current img-src policy without allowing
      // blob: in production. It is local to this owner dialog and never persisted.
      reader.onload = () => {
        if (!active) return;
        if (typeof reader.result !== 'string' || !reader.result.startsWith(`data:${info.mime};base64,`)) {
          update(invalid);
          return;
        }
        void decode(reader.result);
      };
      reader.readAsDataURL(file.slice(0, file.size, info.mime));
    };
    reader.readAsArrayBuffer(file);
    return () => {
      active = false;
      reader.onload = null;
      reader.onerror = null;
      if (reader.readyState === FileReader.LOADING) reader.abort();
      releaseImage();
    };
  }, [file]);
  return file ? (preview?.file === file ? preview.value : loading) : null;
}

function PreviewImage({ preview }: { preview: Extract<LocalPreview, { state: 'ready' }> }) {
  const [unavailable, setUnavailable] = useState(false);
  return unavailable ? <p className="field-error" role="alert">مرورگر نتوانست عکس را نمایش دهد. می‌توانی عکس دیگری انتخاب کنی.</p>
    : <img className="media-preview" src={preview.source} width={preview.width} height={preview.height} alt="پیش‌نمایش تصویر انتخاب‌شده" decoding="async" onError={() => setUnavailable(true)}/>;
}

export function LocalFilePreview({ preview }: { preview: LocalPreview }) {
  return <figure>
    <figcaption className="control-help">پیش‌نمایش فایل انتخاب‌شده</figcaption>
    {preview.state === 'loading' ? <p className="control-help" role="status">در حال آماده‌کردن پیش‌نمایش…</p>
      : preview.state === 'invalid' ? <p className="field-error" role="alert">{preview.message}</p>
      : <PreviewImage preview={preview}/>}
  </figure>;
}
