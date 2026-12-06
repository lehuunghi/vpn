import { readFileSync, writeFileSync } from 'node:fs';
import { resolve, join } from 'node:path';
import { fileURLToPath } from 'node:url';

// Release archives may be preserved from an earlier verified build. Hash the
// assets GitHub actually serves, never the archives from a subsequent rebuild.
export function releaseChecksums(assets, version) {
  if (!/^[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?$/.test(version)) {
    throw new Error('Invalid release version');
  }
  return Object.fromEntries(['amd64', 'arm64'].map(arch => {
    const name = `VPN20-${version}-linux-${arch}.tar.gz`;
    const matches = assets.filter(asset => asset.name === name);
    if (matches.length !== 1 || !/^sha256:[a-f0-9]{64}$/.test(matches[0].digest ?? '') || !(matches[0].size > 0)) {
      throw new Error(`Missing or invalid published archive: ${name}`);
    }
    return [`SHA256SUMS-linux-${arch}.txt`, `${matches[0].digest.slice(7)}  ${name}\n`];
  }));
}

if (process.argv[1] && fileURLToPath(import.meta.url) === resolve(process.argv[1])) {
  const [, , metadata, version, directory] = process.argv;
  const sums = releaseChecksums(JSON.parse(readFileSync(metadata, 'utf8')).assets, version);
  for (const [name, content] of Object.entries(sums)) writeFileSync(join(directory, name), content);
}
