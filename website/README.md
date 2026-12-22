# Singularity documentation site

Use Node.js 24 and npm. Run these commands in `website/`.

```sh
npm ci
npm run dev
```

Open the local URL printed by Next.js. To build and check the static export, run the following command.

```sh
npm run build
```

Serve `out/` from the root of a static web host. The postbuild check verifies
that each Markdown guide has a page and that internal links, section anchors
and local installer links resolve. Run `node scripts/check-export.mjs` to
repeat it on an existing export.

## Maintain the guide

Edit the Markdown in `content/`. Each file starts with an H1 and a plain-text
summary. Use H2 headings for the page outline, fenced code blocks for copyable
examples and blockquotes for notes. The renderer accepts trusted repository
content only.

Register each new filename without its extension in `chapters` in
`app/guide.js`. The introduction lives at `/`. Other chapters use
`/docs/<filename>/`. Chapter order controls navigation and previous/next
links. Section titles generate fragment IDs. Keep links current if you rename
a section, especially the installation downloads and consolidation examples.

Search runs locally in the browser. Open it with Ctrl K, Cmd K or the slash
key. Check new commands against both the current source and the tagged CLI
before including them in the quickstart. The rest of the guide follows the
source tree.

## Bundle installers

From the repository root, run the full build with [these prerequisites](../packaging/README.md).

```sh
bash build.sh
```

The packager writes archives, `manifest.json` and `SHA256SUMS.txt` to
`website/public/downloads/` before Next.js builds the guide. The downloads
table reads the manifest, labels each package by installer type and respects
`--target` selections. A checkout without a manifest links to the GitHub
releases page. Rebuild with `bash build.sh` after changing the CLI or wizard.
Running `npm run build` alone reuses existing packages.

The export check validates the archive links, versioned filenames and
checksums. Only the selected build's archives are included in `out/downloads/`.
Deploy the entire `out/` directory together. See the
[packaging guide](../packaging/README.md) for the native builds and release workflow.

## Deploy over FTP

1. Set repository secrets `FTP_HOST` (hostname only), `FTP_USERNAME` and
   `FTP_PASSWORD`. The server must support explicit FTPS on port 21 with a
   trusted certificate.
2. Run **Build installers and publish alpha** in GitHub Actions. Leave the
   tag blank to build without creating a release.
3. Run **Deploy website via FTP** on the same branch. Leave the run ID blank
   to use its latest successful installer build, or supply the numeric run ID
   from a successful build URL. The website artifact must still be available.
4. Use `.` if the FTP login opens in the website root. Otherwise enter an
   existing directory such as `public_html` relative to the login directory.

The workflow verifies installer checksums and uploads the contents of the
website artifact. Matching paths are overwritten. Other server files remain
in place. The site expects to be served at the domain root.
