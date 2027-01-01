#!/usr/bin/env node

import { execFileSync } from 'node:child_process';
import { readdirSync } from 'node:fs';
import { dirname, join, relative, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);
const repoRoot = resolve(__dirname, '..');

function usage() {
  console.error('Usage: node scripts/release.mjs <version> [--dry-run]');
  console.error('Example: node scripts/release.mjs v0.1.0 --dry-run');
  process.exit(1);
}

function parseArgs(argv) {
  let version = '';
  let dryRun = false;

  for (const arg of argv) {
    if (arg === '--dry-run') {
      dryRun = true;
    } else if (arg === '-h' || arg === '--help') {
      usage();
    } else if (!arg.startsWith('-') && !version) {
      version = arg;
    } else {
      console.error(`Unknown argument: ${arg}`);
      usage();
    }
  }

  if (!version) {
    usage();
  }

  if (!version.startsWith('v')) {
    version = `v${version}`;
  }

  const semverPattern = /^v\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$/;
  if (!semverPattern.test(version)) {
    console.error(`Invalid semantic version: ${version}`);
    process.exit(1);
  }

  return { version, dryRun };
}

function discoverModules(rootDir) {
  const modules = [];

  function walk(currentDir) {
    const entries = readdirSync(currentDir, { withFileTypes: true });
    for (const entry of entries) {
      if (entry.name === '.git' || entry.name === 'node_modules' || entry.name === 'vendor') {
        continue;
      }
      const fullPath = join(currentDir, entry.name);
      if (entry.isDirectory()) {
        walk(fullPath);
      } else if (entry.isFile() && entry.name === 'go.mod') {
        const relDir = relative(rootDir, currentDir).replace(/\\/g, '/');
        modules.push(relDir === '' ? '.' : relDir);
      }
    }
  }

  walk(rootDir);
  return modules.sort();
}

function run(cmd, args, cwd, options = {}) {
  return execFileSync(cmd, args, {
    cwd,
    encoding: 'utf8',
    stdio: options.capture ? ['ignore', 'pipe', 'pipe'] : 'inherit',
  });
}

function assertCleanWorkingTree(cwd) {
  const status = run('git', ['status', '--porcelain'], cwd, { capture: true }).trim();
  if (status.length > 0) {
    console.error('Working tree is not clean. Commit or stash changes before releasing:');
    console.error(status);
    process.exit(1);
  }
}

function main() {
  const { version, dryRun } = parseArgs(process.argv.slice(2));

  console.log(`Preparing synchronized release ${version}${dryRun ? ' (dry-run)' : ''}...`);

  assertCleanWorkingTree(repoRoot);

  const modules = discoverModules(repoRoot);
  if (modules.length === 0) {
    console.log('No Go modules (go.mod) found.');
  } else {
    console.log(`Discovered ${modules.length} module(s): ${modules.join(', ')}`);
  }

  for (const mod of modules) {
    const modDir = mod === '.' ? repoRoot : join(repoRoot, mod);
    console.log(`\n==> Validating module: ${mod}`);
    run('go', ['vet', './...'], modDir);
    run('go', ['test', '-race', './...'], modDir);
  }

  const tags = [version];
  for (const mod of modules) {
    if (mod !== '.') {
      tags.push(`${mod}/${version}`);
    }
  }

  console.log('\nSynchronized tags:');
  for (const tag of tags) {
    console.log(`  - ${tag}`);
  }

  console.log('\nCommands:');
  for (const tag of tags) {
    console.log(`  git tag -a ${tag} -m "Release ${tag}"`);
  }
  console.log(`  git push origin ${tags.join(' ')}`);

  if (dryRun) {
    console.log('\nDry-run complete. No tags were created.');
    return;
  }

  for (const tag of tags) {
    run('git', ['tag', '-a', tag, '-m', `Release ${tag}`], repoRoot);
  }

  console.log('\nTags created locally. Push manually when ready.');
}

main();
