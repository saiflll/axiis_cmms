/**
 * Generator URL QR code — satu sumber untuk semua halaman.
 *
 * dipakai oleh: AccessQR, StockOutCard, SharePortalModal (sebelumnya 3x duplikat).
 */

export interface QrOptions {
  size?: number;
  margin?: number;
}

export function qrUrl(url: string, options: QrOptions = {}): string {
  const { size = 240, margin = 0 } = options;
  return `https://api.qrserver.com/v1/create-qr-code/?size=${size}x${size}&margin=${margin}&data=${encodeURIComponent(
    url
  )}`;
}

/** Salin teks ke clipboard. */
export async function copyText(
  text: string,
  onDone?: (copied: boolean) => void,
  resetMs = 2000
): Promise<void> {
  try {
    await navigator.clipboard.writeText(text);
    onDone?.(true);
    if (resetMs > 0) {
      setTimeout(() => onDone?.(false), resetMs);
    }
  } catch {
    onDone?.(false);
  }
}

/** Buka jendela cetak berisi kartu QR (dipakai AccessQR). */
export function printQrCard(opts: {
  code: string;
  title: string;
  url: string;
  size?: number;
}): void {
  const { code, title, url, size = 220 } = opts;
  const win = window.open('', '_blank', 'width=650,height=650');
  if (!win) return;
  win.document.write(`
    <html>
      <head>
        <title>${code} - ${title}</title>
        <style>
          body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; text-align: center; padding: 30px; margin: 0; }
          .card { border: 2px solid #000; border-radius: 12px; padding: 24px; max-width: 320px; margin: 0 auto; }
          h2 { margin: 0 0 6px 0; font-size: 18px; }
          .code { font-weight: bold; color: #555; font-size: 13px; margin-bottom: 16px; }
          img { width: ${size}px; height: ${size}px; display: block; margin: 0 auto 16px; }
          .url { font-family: monospace; font-size: 10px; word-break: break-all; color: #666; }
        </style>
      </head>
      <body>
        <div class="card">
          <h2>${title}</h2>
          <div class="code">${code}</div>
          <img src="${qrUrl(url, { size })}" alt="QR Code" />
          <div class="url">${url}</div>
        </div>
        <script>
          window.onload = function() { window.print(); window.close(); }
        </script>
      </body>
    </html>
  `);
  win.document.close();
}
