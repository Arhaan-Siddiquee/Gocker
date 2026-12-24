import { createRequire } from 'node:module'
import { writeFile } from 'node:fs/promises'
const sharp = createRequire(new URL('../site/package.json', import.meta.url))('sharp')
const sizes = [16, 24, 32, 48, 64, 128, 256]
const frames = await Promise.all(
  sizes.map((size) => sharp('shared/mark.svg', { density: 384 }).resize(size, size).png().toBuffer()),
)
const header = Buffer.alloc(6 + 16 * frames.length)
header.writeUInt16LE(1, 2)
header.writeUInt16LE(frames.length, 4)
let offset = header.length
for (const [i, frame] of frames.entries()) {
  const at = 6 + 16 * i
  header[at] = header[at + 1] = sizes[i] % 256
  header.writeUInt16LE(1, at + 4)
  header.writeUInt16LE(32, at + 6)
  header.writeUInt32LE(frame.length, at + 8)
  header.writeUInt32LE(offset, at + 12)
  offset += frame.length
}
await writeFile('out/gocker.ico', Buffer.concat([header, ...frames]))
