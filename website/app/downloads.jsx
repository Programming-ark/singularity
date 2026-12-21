import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { ArrowDownToLine, ArrowUpRight } from 'lucide-react';
import { repo } from './guide';

const platforms = [
  ['Windows', 'windows', 'x64', 'ARM64'],
  ['macOS', 'darwin', 'Intel', 'Apple silicon'],
  ['Linux', 'linux', 'x64', 'ARM64'],
];

export default function Downloads() {
  const manifest = join(process.cwd(), 'public', 'downloads', 'manifest.json');
  if (!existsSync(manifest)) {
    return <div className="downloads"><div>
      <a href={repo + '/releases'}>Browse releases on GitHub <ArrowUpRight size={15}/></a>
    </div></div>;
  }
  const { version, packages } = JSON.parse(readFileSync(manifest, 'utf8'));
  return <div className="downloads">
    {platforms.map(([os, id, x64, arm64]) => {
      const builds = packages.filter(p => p.target.startsWith(id + '-'));
      if (!builds.length) return null;
      return <div key={id}><strong>{os}</strong>
        {builds.map(({ target, file, wizard }) => {
          const name = target.endsWith('-arm64') ? arm64 : x64;
          const kind = wizard ? 'Wizard + terminal' : 'Terminal only';
          return <div key={target}>
            <a href={'/downloads/' + file} download aria-label={`Download Singularity for ${os} ${name}, ${kind}`}>
              <ArrowDownToLine size={15}/>{name}
            </a>
            <small>{kind}</small>
          </div>;
        })}
      </div>;
    })}
    <div><span>{version}</span><a href="/downloads/SHA256SUMS.txt">SHA-256 checksums</a></div>
  </div>;
}
