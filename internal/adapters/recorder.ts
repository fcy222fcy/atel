import { spawnSync } from "node:child_process";
import { randomUUID as fileID } from "node:crypto";
import { openSync, unlinkSync, writeSync, closeSync } from "node:fs";
import { tmpdir } from "node:os";
import { join as tempPath } from "node:path";

// Recorder diagnostics can contain payload-derived text. Escape terminal controls
// and bound UTF-8 bytes before sending the message to stderr.
export function terminalDiagnostic(value: string, limit = 2048): string {
  let text = "";
  let bytes = 0;
  for (const character of value) {
    const safe = /[\p{Cc}\p{Cf}\u2028\u2029]/u.test(character)
      ? `\\u${character.codePointAt(0)!.toString(16).padStart(4, "0")}` : character;
    const size = Buffer.byteLength(safe);
    if (bytes + size > limit - 3) return text + "...";
    text += safe;
    bytes += size;
  }
  return text;
}

// Synchronous acknowledgement matters for detached OMP notifications. Avoid
// spawnSync's piped input: EOF can be lost on macOS (nodejs/node#67280).
export function recordEvent(bin: string, args: string[], event: object) {
  const data = Buffer.from(JSON.stringify(event));
  const path = tempPath(tmpdir(), 'atel-' + fileID());
  const fd = openSync(path, 'wx+', 0o600);
  try {
    // Unlink before writing so even a killed host leaves no named payload.
    unlinkSync(path);
    // Positional writes leave the inherited stdin offset at zero.
    for (let offset = 0; offset < data.length;) {
      const n = writeSync(fd, data, offset, data.length - offset, offset);
      if (!n) throw new Error('short write preparing recorder input');
      offset += n;
    }
    const result = spawnSync(bin, args, {
      encoding: 'utf8', timeout: 10000, maxBuffer: 1024 * 1024,
      stdio: [fd, 'ignore', 'pipe'], shell: false,
    });
    if (result.error || result.status !== 0) {
      const error = result.error ? ", error " + (result.error.code || "spawn error") : "";
      const stderr = result.stderr ? "; recorder stderr: " + result.stderr.trim() : "";
      throw new Error(`status ${result.status}, signal ${result.signal}${error}${stderr}`);
    }
  } finally {
    closeSync(fd);
  }
}
