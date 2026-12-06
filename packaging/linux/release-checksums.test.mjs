import { test } from 'node:test';
import assert from 'node:assert/strict';
import { releaseChecksums } from './release-checksums.mjs';

const assets = ['amd64', 'arm64'].map((arch, index) => ({
  name: `VPN20-1.5.1-linux-${arch}.tar.gz`, size: 100,
  digest: `sha256:${String(index + 1).repeat(64)}`,
}));

test('checksums describe preserved public archives, independent of a rebuilt local archive', () => {
  const sums = releaseChecksums(assets, '1.5.1');
  assert.equal(sums['SHA256SUMS-linux-amd64.txt'], `${'1'.repeat(64)}  VPN20-1.5.1-linux-amd64.tar.gz\n`);
  assert.equal(sums['SHA256SUMS-linux-arm64.txt'], `${'2'.repeat(64)}  VPN20-1.5.1-linux-arm64.tar.gz\n`);
});

test('refuses missing, duplicate, empty or unhashed public archives', () => {
  assert.throws(() => releaseChecksums(assets.slice(1), '1.5.1'));
  assert.throws(() => releaseChecksums([...assets, assets[0]], '1.5.1'));
  for (const change of [{ size: 0 }, { digest: null }, { digest: 'sha256:broken' }]) {
    assert.throws(() => releaseChecksums([{ ...assets[0], ...change }, assets[1]], '1.5.1'));
  }
  assert.throws(() => releaseChecksums(assets, '../1.5.1'));
});
