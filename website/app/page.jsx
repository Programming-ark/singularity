import { existsSync } from 'node:fs';
import { join } from 'node:path';
import CopyButton from './copy-button';

const repo = 'https://github.com/Programming-ark/singularity';
const release = 'v0.1.0-alpha.1';
const platforms = [
  { os: 'macOS', id: 'darwin', extension: 'tar.gz', x64: 'Intel', arm64: 'Apple silicon' },
  { os: 'Windows', id: 'windows', extension: 'zip', x64: 'x64', arm64: 'ARM64' },
  { os: 'Linux', id: 'linux', extension: 'tar.gz', x64: 'x64', arm64: 'ARM64' },
];
const sections = [
  ['downloads', 'Downloads'],
  ['quickstart', 'Quickstart'],
  ['workflow', 'Reflections and handoffs'],
  ['workspace', 'Workspace recovery'],
  ['implemented', 'Implemented'],
  ['planned', 'Planned work'],
  ['direction', 'Long-term direction'],
];

function filename(platform, arch) {
  return `singularity-${release}-${platform.id}-${arch}.${platform.extension}`;
}

function Downloads() {
  const assets = [...platforms.flatMap(platform => [filename(platform, 'amd64'), filename(platform, 'arm64')]), 'SHA256SUMS.txt'];
  const bundled = assets.every(asset => existsSync(join(process.cwd(), 'public', 'downloads', asset)));
  const base = bundled ? '/downloads/' : `${repo}/releases/download/${release}/`;

  return <section id="downloads">
    <h2>Download Singularity</h2>
    <p>Choose an installer for your OS and processor. All bundles include a prebuilt CLI and install for your user account. Git must be on your PATH. Go and a source checkout are unnecessary.</p>
    <div className="download-grid">
      {platforms.map(platform => <div className="download-card" key={platform.id}>
        <h3>{platform.os}</h3>
        <a href={base + filename(platform, 'amd64')} download={bundled || undefined} aria-label={`Download Singularity for ${platform.os} ${platform.x64}`}>{platform.x64}</a>
        <a href={base + filename(platform, 'arm64')} download={bundled || undefined} aria-label={`Download Singularity for ${platform.os} ${platform.arm64}`}>{platform.arm64}</a>
      </div>)}
    </div>
    <p className="download-meta"><span>{release}</span> <a href={base + 'SHA256SUMS.txt'}>SHA-256 checksums</a></p>
    <h3>Install the CLI</h3>
    <p>Extract the archive into an empty folder. On macOS or Linux, open that folder in your terminal and run <code>sh install.sh</code>. Follow the installer’s PATH instructions if prompted.</p>
    <p>On Windows, open the extracted folder in PowerShell and run <code>.\install.cmd</code>. Open a fresh terminal after installation. The alpha installers are unsigned.</p>
    <Code label="Verify your installation">{'singularity --help'}</Code>
  </section>;
}

const firstRun = [
  'mkdir singularity-demo && cd singularity-demo',
  'singularity init',
  'git -C .singularity/repo config user.name "Alpha Tester"',
  'git -C .singularity/repo config user.email "alpha@example.test"',
  'singularity checkout users',
  'singularity reflection create --name sign-in --description "Draft sign-in"',
  'singularity checkout sign-in',
  'mkdir -p users',
  'printf "Sign-in notes\\n" > users/sign-in.txt',
  'singularity commit -m "Add sign-in notes"',
  'singularity reflection consolidate',
].join('\n');

function Code({ label, children }) {
  return <div className="code">
    <div className="code-bar"><span>{label}</span><CopyButton value={children} /></div>
    <pre tabIndex={0}><code>{children}</code></pre>
  </div>;
}

export default function Home() {
  return <>
    <a href="#main" className="skip">Skip to content</a>
    <header className="top">
      <div className="frame top-inner">
        <a className="brand" href="#main"><span className="mark" aria-hidden="true" />Singularity</a>
        <nav className="top-links" aria-label="Main navigation">
          <a href="#downloads">Downloads</a><a href="#quickstart">Docs</a><a href="#planned">Roadmap</a><a href={repo}>GitHub</a>
        </nav>
      </div>
    </header>
    <main id="main">
      <section className="hero">
        <div className="frame hero-inner">
          <div className="hero-copy">
            <p className="status">Alpha documentation</p>
            <h1>Ownership-aware<br />workflows for <em>Git.</em></h1>
            <p>Define who owns each path, trace work through reflections, and review changes that cross domain boundaries.</p>
            <div className="actions"><a className="button primary" href="#downloads">Download Singularity</a><a className="button secondary" href="#quickstart">Quickstart</a></div>
          </div>
          <div className="orbit-art" aria-hidden="true">
            <span className="orbit orbit-a" /><span className="orbit orbit-b" /><span className="orbit orbit-c" />
            <span className="planet" /><span className="satellite sat-a" /><span className="satellite sat-b" /><span className="satellite sat-c" />
          </div>
        </div>
      </section>
      <div className="frame docs">
        <aside><nav aria-label="Documentation sections"><p>Documentation</p>{sections.map(([id, label]) => <a href={'#' + id} key={id}>{label}</a>)}</nav></aside>
        <article>
          <Downloads />
          <section id="quickstart">
            <h2>Quickstart</h2>
            <p>Install Singularity using the download for your platform. These examples use Bash or Git Bash.</p>
            <h3>Make your first reflection</h3>
            <p>Use a scratch directory. In the wizard, choose a root branch such as <code>main</code>, select Monolith, and create two domains named <code>users</code> and <code>finance</code> with paths <code>users/**</code> and <code>finance/**</code>. Answer Yes when asked to require work to merge through its domain branch, select Create Handoff, and confirm initialization.</p>
            <Code label="Scratch workspace">{firstRun}</Code>
            <p>The final command applies the sign-in change to the <code>users</code> domain branch. Your active context remains <code>sign-in</code>.</p>
          </section>
          <section id="workflow">
            <h2>Reflections and handoffs</h2>
            <p>A domain owns a set of paths. A reflection is a logical branch for a piece of work. It inherits an owning domain and consolidates toward its parent. With Create Handoff enabled, work that touches another domain can be proposed for review.</p>
            <p>Continue from <code>sign-in</code>. The first consolidation below reports a blocked result and creates a pending handoff. Copy its ID from the list into the approval command.</p>
            <Code label="Propose and approve a cross-domain change">{[
              'mkdir -p finance',
              'printf "Reporting notes\\n" > finance/report.txt',
              'singularity commit -m "Draft finance reporting notes"',
              'singularity reflection consolidate --handoff-mode wait',
              'singularity handoff list --target finance --status pending',
              'singularity checkout finance',
              'singularity handoff approve HANDOFF_ID --reason "Reviewed reporting notes"',
              'singularity checkout sign-in',
              'singularity reflection consolidate --handoff-mode wait',
            ].join('\n')}</Code>
            <p>Wait mode holds the entire range while approvals are pending. Split mode can apply the in-domain work first. Approval checks the active local context and records the local OS username.</p>
          </section>
          <section id="workspace">
            <h2>Workspace recovery</h2>
            <p>While a reflection is active, inspect changes and preview a reset. Applying a reset saves one recovery snapshot for the reflection and replaces its previous snapshot.</p>
            <Code label="Preview, reset, and restore">{[
              'printf "Follow-up notes\\n" >> users/sign-in.txt',
              'singularity workspace status',
              'singularity workspace diff --parent',
              'singularity workspace reset --tracked',
              'singularity workspace reset --tracked --apply',
              'singularity workspace restore',
              'singularity workspace restore --apply',
            ].join('\n')}</Code>
            <p>A tracked reset restores paths from the reflection commit. An untracked reset checks each current untracked path against the parent and removes paths absent there. Restore requires the reflection base tree to match the snapshot.</p>
          </section>
          <section id="implemented">
            <h2>Implemented</h2>
            <ul><li>Local initialization with domain ownership and a managed Git repository.</li><li>Reflection creation, lineage inspection, archival, and deletion.</li><li>Workspace checkout and snapshots, local commits, and previewable reset and restore.</li><li>Ownership checks during consolidation and cross-domain handoffs with wait and split modes.</li></ul>
          </section>
          <section id="planned">
            <h2>Planned work</h2>
            <ul><li>Reflection tags for categorization and discovery.</li><li>Migrations between root contexts, with verification of policy and CI evidence.</li><li>Broader governance event coverage and reporting.</li></ul>
            <p>These are design proposals. Alpha usage examples rely on current CLI commands.</p>
          </section>
          <section id="direction">
            <h2>Long-term direction</h2>
            <p>Make ownership and responsibility visible as work moves between teams, with verifiable approvals and audit history alongside Git history.</p>
          </section>
        </article>
      </div>
    </main>
    <footer><div className="frame footer-inner"><span>Singularity documentation</span><a href={repo + '/issues'}>Give alpha feedback</a></div></footer>
  </>;
}
